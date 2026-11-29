package broadcast

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

const (
	maxSegmentBytes = 64 << 20
	hashPrefixBytes = 64 * 1024
	maxInitialScan  = 10 // entries a new session looks at on its first poll
	segmentRetries  = 2
	sourceUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
)

// HLSTiming holds the times of the HLS extractor.
type HLSTiming struct {
	PollInterval      time.Duration
	StallTimeout      time.Duration
	SegmentRetryDelay time.Duration
	BackoffMin        time.Duration
	BackoffMax        time.Duration
	// MaxFailedSessions in a row means the signal is lost.
	MaxFailedSessions int
}

// DefaultHLSTiming returns the production times.
func DefaultHLSTiming() HLSTiming {
	return HLSTiming{
		PollInterval:      2 * time.Second,
		StallTimeout:      12 * time.Second,
		SegmentRetryDelay: 500 * time.Millisecond,
		BackoffMin:        time.Second,
		BackoffMax:        5 * time.Second,
		MaxFailedSessions: 5,
	}
}

// HLSExtractor obtains segments from signals that already are m3u8. A source
// session resolves the signal URL once (redirects and master playlist) and then
// polls the resolved address. It keeps no state between calls.
type HLSExtractor struct {
	client *http.Client
	timing HLSTiming
}

// NewHLSExtractor creates an HLSExtractor.
//
// Parameters:
//   - client: HTTP client, which defines the request timeout.
//   - timing: polling and retry times.
//
// Returns the extractor.
func NewHLSExtractor(client *http.Client, timing HLSTiming) HLSExtractor {
	return HLSExtractor{
		client: client,
		timing: timing,
	}
}

// Supports accepts every signal that does not need a browser.
//
// Parameters:
//   - signal: signal to check.
//
// Returns true if it can be extracted.
func (ex *HLSExtractor) Supports(signal Signal) bool {
	return !signal.NeedBrowser
}

// sourceSession is one resolution of the signal URL and its polling.
type sourceSession struct {
	started time.Time
	cancel  context.CancelFunc
}

type sessionEvent struct {
	session *sourceSession
	batch   []Candidate
	initial bool
	err     error
}

// Extract runs the source sessions. With NeedRefresh, a new session is opened
// every RefreshRate while the current one keeps delivering until the new one
// does. A failed session is replaced at once, with backoff if it fails again.
//
// Parameters:
//   - ctx: cancels the extraction.
//   - signal: signal to extract.
//   - sink: destination of the segments.
//
// Returns ctx.Err() on cancellation, or ErrSignalLost.
func (ex *HLSExtractor) Extract(ctx context.Context, signal Signal, sink SegmentSinkGateway) error {
	var wg sync.WaitGroup
	defer wg.Wait()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	events := make(chan sessionEvent)
	start := func() *sourceSession {
		sessionCtx, sessionCancel := context.WithCancel(ctx)
		session := &sourceSession{started: time.Now(), cancel: sessionCancel}
		wg.Go(func() {
			defer sessionCancel()
			ex.runSession(sessionCtx, session, signal.URL, sink, events)
		})
		return session
	}

	var (
		current, next *sourceSession
		failures      int
		backoff       time.Duration
		retryAt       time.Time
	)

	ticker := time.NewTicker(min(ex.timing.PollInterval, 500*time.Millisecond))
	defer ticker.Stop()

	current = start()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-ticker.C:

		case ev := <-events:
			if ev.session != current && ev.session != next {
				continue // late event of a replaced session
			}

			if ev.err != nil {
				failures++
				if failures >= ex.timing.MaxFailedSessions {
					return ErrSignalLost
				}
				slog.Warn("source session failed", "error", ev.err, "failures", failures)

				// The first failure is retried at once.
				retryAt = time.Now().Add(backoff)
				backoff = min(max(backoff*2, ex.timing.BackoffMin), ex.timing.BackoffMax)

				if ev.session == next {
					next = nil
				} else {
					current = nil
				}
				break
			}

			sink.Ingest(ev.batch, ev.initial)
			if hasData(ev.batch) {
				failures, backoff = 0, 0
			}
			if ev.session == next {
				if current != nil {
					current.cancel()
				}
				current, next = next, nil
			}
		}

		now := time.Now()
		switch {
		case current == nil && next == nil && !now.Before(retryAt):
			current = start()
		case signal.NeedRefresh && current != nil && next == nil &&
			now.Sub(current.started) >= signal.RefreshRate && !now.Before(retryAt):
			next = start()
		}
	}
}

// runSession resolves the signal and polls it until it fails or is canceled.
//
// Parameters:
//   - ctx: cancels the session.
//   - session: identity sent with every event.
//   - signalURL: original address of the signal.
//   - sink: used to avoid downloading known segments.
//   - events: where batches and the final error are sent.
func (ex *HLSExtractor) runSession(ctx context.Context, session *sourceSession, signalURL string, sink SegmentSinkGateway, events chan<- sessionEvent) {
	send := func(ev sessionEvent) {
		ev.session = session
		select {
		case events <- ev:
		case <-ctx.Done():
		}
	}

	playlist, base, err := ex.resolve(ctx, signalURL)
	if err != nil {
		send(sessionEvent{err: err})
		return
	}

	handled := map[string]struct{}{}
	initial := true
	lastNew := time.Now()

	for {
		var batch []Candidate
		batch, handled = ex.collect(ctx, playlist, base, handled, sink, initial)
		if ctx.Err() != nil {
			return
		}

		if len(batch) > 0 {
			if hasData(batch) {
				lastNew = time.Now()
			}
			send(sessionEvent{batch: batch, initial: initial})
			initial = false
		}

		if time.Since(lastNew) > ex.timing.StallTimeout {
			send(sessionEvent{err: ErrStalledSource})
			return
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(ex.timing.PollInterval):
		}

		playlist, _, err = ex.fetchPlaylist(ctx, base.String())
		if err != nil {
			send(sessionEvent{err: err})
			return
		}
	}
}

// resolve follows redirects and, for a master playlist, picks the variant with
// the highest bandwidth.
//
// Parameters:
//   - ctx: request context.
//   - signalURL: original address of the signal.
//
// Returns the media playlist and its final address.
func (ex *HLSExtractor) resolve(ctx context.Context, signalURL string) (hlsPlaylist, *url.URL, error) {
	playlist, base, err := ex.fetchPlaylist(ctx, signalURL)
	if err != nil || !playlist.isMaster {
		return playlist, base, err
	}

	if len(playlist.variants) == 0 {
		return hlsPlaylist{}, nil, ErrInvalidPlaylist
	}

	best := playlist.variants[0]
	for _, v := range playlist.variants[1:] {
		if v.bandwidth > best.bandwidth {
			best = v
		}
	}

	address, err := base.Parse(best.uri)
	if err != nil {
		return hlsPlaylist{}, nil, ErrInvalidPlaylist
	}

	media, mediaBase, err := ex.fetchPlaylist(ctx, address.String())
	if err == nil && media.isMaster {
		return hlsPlaylist{}, nil, ErrInvalidPlaylist
	}

	return media, mediaBase, err
}

// collect downloads the segments of the playlist not yet handled by the session.
//
// Parameters:
//   - ctx: request context.
//   - playlist: latest media playlist.
//   - base: address the segments are relative to.
//   - handled: segments handled in the previous poll.
//   - sink: used to avoid downloading known segments.
//   - initial: whether it is the first poll of the session.
//
// Returns the batch and the segments handled in this playlist only, which keeps
// the memory of long sessions bounded.
func (ex *HLSExtractor) collect(ctx context.Context, playlist hlsPlaylist, base *url.URL, handled map[string]struct{}, sink SegmentSinkGateway, initial bool) ([]Candidate, map[string]struct{}) {
	usePath := uniquePaths(playlist, base)
	skip := 0
	if initial {
		skip = len(playlist.segments) - maxInitialScan
	}

	seen := make(map[string]struct{}, len(playlist.segments))
	var batch []Candidate

	for i, seg := range playlist.segments {
		address, err := base.Parse(seg.uri)
		if err != nil {
			slog.Warn("invalid segment address", "sequence", seg.seq)
			continue
		}

		id := address.String()
		if seg.hasSeq {
			id = "seq:" + strconv.FormatInt(seg.seq, 10)
		} else if usePath {
			id = address.Path
		}

		seen[id] = struct{}{}
		if _, ok := handled[id]; ok || i < skip {
			continue
		}

		keys := cheapKeys(seg, address, usePath)
		if len(keys) > 0 && sink.HasSeen(keys) {
			batch = append(batch, Candidate{Duration: seg.duration, Keys: keys})
			continue
		}

		data, contentType, err := ex.fetchSegment(ctx, address.String())
		if err != nil {
			if ctx.Err() != nil {
				return nil, seen
			}
			slog.Error("segment skipped after retries", "sequence", seg.seq, "error", err)
			continue
		}

		sum := sha256.Sum256(data[:min(len(data), hashPrefixBytes)])
		batch = append(batch, Candidate{
			Duration:    seg.duration,
			Keys:        append(keys, fmt.Sprintf("hash:%.3f:%x", seg.duration, sum[:16])),
			Data:        data,
			ContentType: contentType,
		})
	}

	return batch, seen
}

// get requests an address without cache. Errors never include the address,
// which may carry credentials.
//
// Parameters:
//   - ctx: request context.
//   - address: address to request.
//   - limit: maximum body size.
//
// Returns the body and the response, or a source error.
func (ex *HLSExtractor) get(ctx context.Context, address string, limit int64) ([]byte, *http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, nil, ErrSourceRequest
	}
	req.Header.Set("User-Agent", sourceUserAgent)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Cache-Control", "no-cache, no-store")
	req.Header.Set("Pragma", "no-cache")

	resp, err := ex.client.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			slog.Debug("source request error", "error", urlErr.Err)
		}
		return nil, nil, ErrSourceRequest
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, nil, ErrSourceStatus
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	if err != nil {
		return nil, nil, ErrSourceRequest
	}

	return body, resp, nil
}

// fetchPlaylist requests a playlist.
//
// Parameters:
//   - ctx: request context.
//   - address: address of the playlist.
//
// Returns the playlist and the address after redirects.
func (ex *HLSExtractor) fetchPlaylist(ctx context.Context, address string) (hlsPlaylist, *url.URL, error) {
	body, resp, err := ex.get(ctx, address, maxPlaylistBytes)
	if err != nil {
		return hlsPlaylist{}, nil, err
	}

	playlist, err := parseHLS(string(body))
	if err != nil {
		return hlsPlaylist{}, nil, err
	}

	return playlist, resp.Request.URL, nil
}

// fetchSegment downloads a segment, with retries.
//
// Parameters:
//   - ctx: request context.
//   - address: address of the segment.
//
// Returns the data and its content type (MPEG-TS if the source sends none).
func (ex *HLSExtractor) fetchSegment(ctx context.Context, address string) ([]byte, string, error) {
	var lastErr error

	for attempt := range segmentRetries + 1 {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, "", ctx.Err()
			case <-time.After(ex.timing.SegmentRetryDelay):
			}
		}

		data, resp, err := ex.get(ctx, address, maxSegmentBytes)
		if err == nil && len(data) == 0 {
			err = ErrEmptySegment
		}
		if err != nil {
			lastErr = err
			continue
		}

		contentType := resp.Header.Get("Content-Type")
		if contentType == "" {
			contentType = "video/mp2t"
		}

		return data, contentType, nil
	}

	return nil, "", lastErr
}

// hasData reports whether the batch brings some new video.
//
// Parameters:
//   - batch: segments of a poll.
//
// Returns true if any of them carries data.
func hasData(batch []Candidate) bool {
	for _, c := range batch {
		if c.Data != nil {
			return true
		}
	}

	return false
}

// uniquePaths reports whether the path alone identifies every segment.
//
// Parameters:
//   - playlist: media playlist.
//   - base: address the segments are relative to.
//
// Returns false if two segments share a path.
func uniquePaths(playlist hlsPlaylist, base *url.URL) bool {
	seen := make(map[string]struct{}, len(playlist.segments))
	for _, seg := range playlist.segments {
		address, err := base.Parse(seg.uri)
		if err != nil || address.Path == "" {
			return false
		}
		if _, dup := seen[address.Path]; dup {
			return false
		}
		seen[address.Path] = struct{}{}
	}

	return true
}

// cheapKeys builds the deduplication keys known without downloading.
//
// Parameters:
//   - seg: segment of the playlist.
//   - address: resolved address of the segment.
//   - usePath: whether the path identifies it.
//
// Returns the keys, which may be none.
func cheapKeys(seg hlsSegment, address *url.URL, usePath bool) []string {
	keys := make([]string, 0, 4)
	if !seg.pdt.IsZero() {
		keys = append(keys, "pdt:"+strconv.FormatInt(seg.pdt.UnixMilli(), 10))
	}
	if seg.hasSeq {
		keys = append(keys, fmt.Sprintf("seq:%d:%.3f", seg.seq, seg.duration))
	}
	if usePath {
		keys = append(keys, "path:"+address.Path)
	}

	return keys
}
