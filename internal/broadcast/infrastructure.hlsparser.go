package broadcast

import (
	"bufio"
	"strconv"
	"strings"
	"time"
)

const maxPlaylistBytes = 4 << 20

type hlsVariant struct {
	bandwidth int64
	uri       string
}

type hlsSegment struct {
	duration float64
	uri      string
	pdt      time.Time
	seq      int64
	hasSeq   bool
}

type hlsPlaylist struct {
	isMaster bool
	variants []hlsVariant
	segments []hlsSegment
}

// parseHLS reads an m3u8 playlist, ignoring blank lines and unknown tags.
//
// Parameters:
//   - body: playlist text.
//
// Returns the playlist, or ErrInvalidPlaylist.
func parseHLS(body string) (hlsPlaylist, error) {
	var (
		pl          hlsPlaylist
		pending     hlsSegment
		variant     *hlsVariant
		sequence    int64
		hasSequence bool
		sawHeader   bool
		haveInf     bool
	)

	scanner := bufio.NewScanner(strings.NewReader(body))
	scanner.Buffer(make([]byte, 0, 64*1024), maxPlaylistBytes)

	for scanner.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\ufeff"))
		if line == "" {
			continue
		}

		if !strings.HasPrefix(line, "#") {
			switch {
			case variant != nil:
				variant.uri = line
				pl.variants = append(pl.variants, *variant)
				variant = nil
			case haveInf:
				pending.uri = line
				pl.segments = append(pl.segments, pending)
				pending, haveInf = hlsSegment{}, false
			}
			continue
		}

		tag, value, _ := strings.Cut(line, ":")
		value = strings.TrimSpace(value)
		switch strings.ToUpper(tag) {
		case "#EXTM3U":
			sawHeader = true
		case "#EXT-X-MEDIA-SEQUENCE":
			if v, err := strconv.ParseInt(value, 10, 64); err == nil {
				sequence, hasSequence = v, true
			}
		case "#EXTINF":
			text, _, _ := strings.Cut(value, ",")
			if d, err := strconv.ParseFloat(strings.TrimSpace(text), 64); err == nil && d > 0 {
				pending.duration = d
			}
			haveInf = true
		case "#EXT-X-PROGRAM-DATE-TIME":
			pending.pdt = parseProgramDateTime(value)
		case "#EXT-X-STREAM-INF":
			pl.isMaster = true
			variant = &hlsVariant{bandwidth: parseBandwidth(value)}
		}
	}

	if scanner.Err() != nil || (!sawHeader && len(pl.segments) == 0 && len(pl.variants) == 0) {
		return hlsPlaylist{}, ErrInvalidPlaylist
	}

	for i := range pl.segments {
		pl.segments[i].seq = sequence + int64(i)
		pl.segments[i].hasSeq = hasSequence
	}

	return pl, nil
}

// parseProgramDateTime reads the date of a segment.
//
// Parameters:
//   - value: tag value.
//
// Returns the date, or the zero time if the value is not one.
func parseProgramDateTime(value string) time.Time {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999Z0700"} {
		if t, err := time.Parse(layout, value); err == nil {
			return t
		}
	}

	return time.Time{}
}

// parseBandwidth finds BANDWIDTH in an attribute list whose quoted values may
// contain commas.
//
// Parameters:
//   - attributes: attribute list of a variant.
//
// Returns the bandwidth, or zero if there is none.
func parseBandwidth(attributes string) int64 {
	quoted := false
	fields := strings.FieldsFunc(attributes, func(r rune) bool {
		if r == '"' {
			quoted = !quoted
		}
		return r == ',' && !quoted
	})

	for _, field := range fields {
		key, value, _ := strings.Cut(field, "=")
		if strings.EqualFold(strings.TrimSpace(key), "BANDWIDTH") {
			bandwidth, _ := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
			return bandwidth
		}
	}

	return 0
}
