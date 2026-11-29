package tvchannels

import (
	"encoding/json"
	"net/http"
	"time"
)

// TvChannelRequest represents the JSON body of an HTTP request
// to create or replace a TV channel.
type TvChannelRequest struct {
	ID           string          `json:"id,omitempty"`
	Name         string          `json:"name,omitempty"`
	Logo         string          `json:"logo,omitempty"`
	ListPosition int             `json:"listPosition,omitempty"`
	Status       TVChannelStatus `json:"status,omitempty"`
	Signals      []struct {
		URL                string `json:"url,omitempty"`
		Priority           int    `json:"priority,omitempty"`
		NeedBrowser        bool   `json:"needBrowser,omitempty"`
		NeedRefresh        bool   `json:"needRefresh,omitempty"`
		RefreshRateSeconds int    `json:"refreshRateSeconds,omitempty"`
		BufferEnabled      bool   `json:"bufferEnabled,omitempty"`
		BufferSize         int    `json:"bufferSize,omitempty"`
	} `json:"signals"`
}

// ToChannel converts the HTTP request into a domain TvChannel,
// taking up to a maximum of 5 signals.
// It returns the resulting TvChannel.
func (req *TvChannelRequest) ToChannel() TvChannel {
	signals := TvSignalSet{}
	for i, sig := range req.Signals {
		if i >= 5 {
			break
		}

		signals[i].URL = sig.URL
		signals[i].Priority = sig.Priority
		signals[i].NeedBrowser = sig.NeedBrowser
		signals[i].NeedRefresh = sig.NeedRefresh
		signals[i].RefreshRateSeconds = sig.RefreshRateSeconds
		signals[i].BufferEnabled = sig.BufferEnabled
		signals[i].BufferSize = sig.BufferSize
	}

	return TvChannel{
		ID:           req.ID,
		Name:         req.Name,
		Logo:         req.Logo,
		ListPosition: req.ListPosition,
		Status:       req.Status,
		Signals:      signals,
	}
}

// TvChannelResponse represents the JSON body of an HTTP response
// with the data of a TV channel.
type TvChannelResponse struct {
	ID           string          `json:"id,omitempty"`
	Name         string          `json:"name,omitempty"`
	Logo         string          `json:"logo,omitempty"`
	ListPosition int             `json:"listPosition,omitempty"`
	Status       TVChannelStatus `json:"status,omitempty"`
	Signals      []struct {
		URL                string `json:"url,omitempty"`
		Priority           int    `json:"priority,omitempty"`
		NeedBrowser        bool   `json:"needBrowser,omitempty"`
		NeedRefresh        bool   `json:"needRefresh,omitempty"`
		RefreshRateSeconds int    `json:"refreshRateSeconds,omitempty"`
		BufferEnabled      bool   `json:"bufferEnabled,omitempty"`
		BufferSize         int    `json:"bufferSize,omitempty"`
	} `json:"signals"`
	CreatedAt time.Time `json:"createdAt,omitempty"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
}

// send writes the channel response in JSON format.
// It receives w, the http.ResponseWriter to write to, and status,
// the HTTP status code to send (for example 200 or 201).
func (resp TvChannelResponse) send(w http.ResponseWriter, status int) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}

// TvChannelResponseBuilder is an alias of TvChannel that allows
// building a TvChannelResponse from a domain channel.
type TvChannelResponseBuilder TvChannel

// build converts the domain channel into a TvChannelResponse,
// skipping empty signals.
// It returns the resulting TvChannelResponse.
func (builder TvChannelResponseBuilder) build() TvChannelResponse {
	signals := []struct {
		URL                string `json:"url,omitempty"`
		Priority           int    `json:"priority,omitempty"`
		NeedBrowser        bool   `json:"needBrowser,omitempty"`
		NeedRefresh        bool   `json:"needRefresh,omitempty"`
		RefreshRateSeconds int    `json:"refreshRateSeconds,omitempty"`
		BufferEnabled      bool   `json:"bufferEnabled,omitempty"`
		BufferSize         int    `json:"bufferSize,omitempty"`
	}{}

	for _, sig := range builder.Signals {
		if sig.Empty() {
			continue
		}

		signals = append(signals, struct {
			URL                string `json:"url,omitempty"`
			Priority           int    `json:"priority,omitempty"`
			NeedBrowser        bool   `json:"needBrowser,omitempty"`
			NeedRefresh        bool   `json:"needRefresh,omitempty"`
			RefreshRateSeconds int    `json:"refreshRateSeconds,omitempty"`
			BufferEnabled      bool   `json:"bufferEnabled,omitempty"`
			BufferSize         int    `json:"bufferSize,omitempty"`
		}{
			URL:                sig.URL,
			Priority:           sig.Priority,
			NeedBrowser:        sig.NeedBrowser,
			NeedRefresh:        sig.NeedRefresh,
			RefreshRateSeconds: sig.RefreshRateSeconds,
			BufferEnabled:      sig.BufferEnabled,
			BufferSize:         sig.BufferSize,
		})
	}

	return TvChannelResponse{
		ID:           builder.ID,
		Name:         builder.Name,
		Logo:         builder.Logo,
		ListPosition: builder.ListPosition,
		Status:       builder.Status,
		Signals:      signals,
		CreatedAt:    builder.CreatedAt,
		UpdatedAt:    builder.UpdatedAt,
	}
}

// TvChannelResponseList represents a list of TV channel responses.
type TvChannelResponseList []TvChannelResponse

// send writes the channel list in JSON format.
// It receives w, the http.ResponseWriter to write to, and status,
// the HTTP status code to send.
func (resp TvChannelResponseList) send(w http.ResponseWriter, status int) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}

// TvChannelListResponseBuilder is an alias of a list of TvChannel that
// allows building a TvChannelResponseList from domain channels.
type TvChannelListResponseBuilder []TvChannel

// build converts the list of domain channels into a TvChannelResponseList.
// It returns the resulting response list.
func (builder TvChannelListResponseBuilder) build() TvChannelResponseList {
	list := make(TvChannelResponseList, len(builder))
	for i, channel := range builder {
		list[i] = TvChannelResponseBuilder(channel).build()
	}

	return list
}
