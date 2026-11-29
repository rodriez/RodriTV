package broadcast

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// PlaylistResponse is the body of the .m3u8 of a channel.
type PlaylistResponse string

// send writes the playlist.
// It receives w, the writer, and status, the HTTP status code.
func (resp PlaylistResponse) send(w http.ResponseWriter, status int) {
	w.Header().Add("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Add("Cache-Control", "no-cache, no-store")
	w.Header().Add("Content-Length", strconv.Itoa(len(resp)))
	w.WriteHeader(status)
	_, _ = w.Write([]byte(resp))
}

// PlaylistResponseBuilder is a Window to be rendered as a live playlist.
type PlaylistResponseBuilder Window

// build renders the playlist, with segment addresses relative to it.
// It returns the resulting PlaylistResponse.
func (builder PlaylistResponseBuilder) build() PlaylistResponse {
	var b strings.Builder
	b.WriteString("#EXTM3U\n#EXT-X-VERSION:3\n")
	fmt.Fprintf(&b, "#EXT-X-TARGETDURATION:%d\n", builder.TargetDuration)
	fmt.Fprintf(&b, "#EXT-X-MEDIA-SEQUENCE:%d\n", builder.MediaSequence)
	fmt.Fprintf(&b, "#EXT-X-DISCONTINUITY-SEQUENCE:%d\n", builder.DiscontinuitySequence)

	for _, seg := range builder.Segments {
		if seg.Discontinuity {
			b.WriteString("#EXT-X-DISCONTINUITY\n")
		}
		fmt.Fprintf(&b, "#EXTINF:%.3f,\nseg/%d.ts\n", seg.Duration, seg.Seq)
	}

	return PlaylistResponse(b.String())
}

// SegmentResponse is the video of a segment.
type SegmentResponse Segment

// send writes the segment.
// It receives w, the writer, and status, the HTTP status code.
func (resp SegmentResponse) send(w http.ResponseWriter, status int) {
	w.Header().Add("Content-Type", resp.ContentType)
	w.Header().Add("Cache-Control", "no-cache")
	w.Header().Add("Content-Length", strconv.Itoa(len(resp.Data)))
	w.WriteHeader(status)
	_, _ = w.Write(resp.Data)
}
