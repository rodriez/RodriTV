package channellist

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// m3uSanitizer removes the characters that would break an entry of the list.
var m3uSanitizer = strings.NewReplacer("\r", "", "\n", "", `"`, "")

// M3UResponse is the body of a .m3u channel list.
type M3UResponse string

// send writes the list.
// It receives w, the http.ResponseWriter to write to, and status,
// the HTTP status code to send.
func (resp M3UResponse) send(w http.ResponseWriter, status int) {
	w.Header().Add("Content-Type", "audio/x-mpegurl; charset=utf-8")
	w.Header().Add("Cache-Control", "no-cache")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(resp))
}

// ReloadResponse tells whether a reload replaced the list.
type ReloadResponse struct {
	Updated bool `json:"updated"`
}

// send writes the result of a reload in JSON format.
// It receives w, the http.ResponseWriter to write to, and status,
// the HTTP status code to send.
func (resp ReloadResponse) send(w http.ResponseWriter, status int) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}

// M3UResponseBuilder builds a M3UResponse from the channels.
type M3UResponseBuilder struct {
	// Host is the address the viewer used to reach Core.
	Host     string
	Channels []Channel
}

// build renders one entry per channel, pointing to its .m3u8 endpoint.
// The logo attribute is left out when the channel has none.
// It returns the resulting M3UResponse.
func (builder M3UResponseBuilder) build() M3UResponse {
	var list strings.Builder
	list.WriteString("#EXTM3U\n")

	for _, c := range builder.Channels {
		fmt.Fprintf(&list, `#EXTINF:-1 tvg-id="%s"`, m3uSanitizer.Replace(c.ID))
		if c.Logo != "" {
			fmt.Fprintf(&list, ` tvg-logo="%s"`, m3uSanitizer.Replace(c.Logo))
		}

		fmt.Fprintf(&list, ",%s\n", m3uSanitizer.Replace(c.Name))
		fmt.Fprintf(&list, "http://%s/channels/%s/index.m3u8\n", builder.Host, url.PathEscape(c.ID))
	}

	return M3UResponse(list.String())
}
