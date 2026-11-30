package channellist

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
)

// ChannelRecord represents a channel as returned by RodriTV API.
type ChannelRecord struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	Logo         string        `json:"logo"`
	ListPosition int           `json:"listPosition"`
	Status       ChannelStatus `json:"status"`
	Signals      []struct {
		URL                string `json:"url"`
		Priority           int    `json:"priority"`
		NeedBrowser        bool   `json:"needBrowser"`
		NeedRefresh        bool   `json:"needRefresh"`
		RefreshRateSeconds int    `json:"refreshRateSeconds"`
		BufferEnabled      bool   `json:"bufferEnabled"`
		BufferSize         int    `json:"bufferSize"`
	} `json:"signals"`
}

// ToChannel converts the record into a domain Channel.
// It returns the resulting Channel.
func (rec ChannelRecord) ToChannel() Channel {
	signals := make([]Signal, len(rec.Signals))
	for i, sig := range rec.Signals {
		signals[i] = Signal(sig)
	}

	return Channel{
		ID:           rec.ID,
		Name:         rec.Name,
		Logo:         rec.Logo,
		ListPosition: rec.ListPosition,
		Status:       rec.Status,
		Signals:      signals,
	}
}

// ChannelRecordBuilder converts a domain Channel into its record.
type ChannelRecordBuilder Channel

// build creates the record of the channel.
// It returns the resulting ChannelRecord.
func (builder ChannelRecordBuilder) build() ChannelRecord {
	rec := ChannelRecord{
		ID:           builder.ID,
		Name:         builder.Name,
		Logo:         builder.Logo,
		ListPosition: builder.ListPosition,
		Status:       builder.Status,
	}

	for _, sig := range builder.Signals {
		rec.Signals = append(rec.Signals, struct {
			URL                string `json:"url"`
			Priority           int    `json:"priority"`
			NeedBrowser        bool   `json:"needBrowser"`
			NeedRefresh        bool   `json:"needRefresh"`
			RefreshRateSeconds int    `json:"refreshRateSeconds"`
			BufferEnabled      bool   `json:"bufferEnabled"`
			BufferSize         int    `json:"bufferSize"`
		}(sig))
	}

	return rec
}

// APIChannelSource reads the channels from RodriTV API.
type APIChannelSource struct {
	baseURL string
	client  *http.Client
}

// NewAPIChannelSource creates an APIChannelSource.
//
// Parameters:
//   - baseURL: address of RodriTV API, without the resource path.
//   - client: HTTP client, which defines the request timeout.
//
// Returns the source.
func NewAPIChannelSource(baseURL string, client *http.Client) APIChannelSource {
	return APIChannelSource{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  client,
	}
}

// ListChannels requests every registered channel to the API.
//
// Parameters:
//   - ctx: request context.
//
// Returns the channels, or ErrSourceUnavailable if the request fails or the
// response cannot be read.
func (src *APIChannelSource) ListChannels(ctx context.Context) ([]Channel, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src.baseURL+"/api/v1/channels", nil)
	if err != nil {
		slog.Error("error building the channels request", "error", err)
		return nil, ErrSourceUnavailable
	}

	resp, err := src.client.Do(req)
	if err != nil {
		slog.Error("error requesting the channels", "error", err)
		return nil, ErrSourceUnavailable
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		slog.Error("unexpected status requesting the channels", "status", resp.StatusCode)
		return nil, ErrSourceUnavailable
	}

	records := []ChannelRecord{}
	if err := json.NewDecoder(resp.Body).Decode(&records); err != nil {
		slog.Error("error decoding the channels", "error", err)
		return nil, ErrSourceUnavailable
	}

	channels := make([]Channel, len(records))
	for i, rec := range records {
		channels[i] = rec.ToChannel()
	}

	return channels, nil
}
