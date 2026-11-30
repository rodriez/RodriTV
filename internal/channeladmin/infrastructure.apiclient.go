package channeladmin

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

// ChannelRecord represents a channel as exchanged with RodriTV API.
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

// APIClient manages the channels through RodriTV API. Signal URLs carry
// credentials, so request and response bodies are never logged.
type APIClient struct {
	baseURL string
	client  *http.Client
}

// NewAPIClient creates an APIClient.
//
// Parameters:
//   - baseURL: address of RodriTV API, without the resource path.
//   - client: HTTP client, which defines the request timeout.
//
// Returns the client.
func NewAPIClient(baseURL string, client *http.Client) APIClient {
	return APIClient{
		baseURL: strings.TrimRight(baseURL, "/") + "/api/v1/channels",
		client:  client,
	}
}

// List requests every registered channel.
//
// Parameters:
//   - ctx: request context.
//
// Returns the channels, or ErrAPIUnavailable.
func (api *APIClient) List(ctx context.Context) ([]Channel, error) {
	records := []ChannelRecord{}
	found, err := api.call(ctx, http.MethodGet, api.baseURL, nil, &records)
	if err != nil {
		return nil, err
	}

	if !found {
		slog.Error("channel list not found in the api, check its address")
		return nil, ErrAPIUnavailable
	}

	channels := make([]Channel, len(records))
	for i, rec := range records {
		channels[i] = rec.ToChannel()
	}

	return channels, nil
}

// Get requests one channel.
//
// Parameters:
//   - ctx: request context.
//   - id: channel identifier.
//
// Returns the channel, an empty Channel if it does not exist, or
// ErrAPIUnavailable.
func (api *APIClient) Get(ctx context.Context, id string) (Channel, error) {
	rec := ChannelRecord{}
	found, err := api.call(ctx, http.MethodGet, api.baseURL+"/"+url.PathEscape(id), nil, &rec)
	if err != nil || !found {
		return Channel{}, err
	}

	return rec.ToChannel(), nil
}

// Create registers a new channel.
//
// Parameters:
//   - ctx: request context.
//   - candidate: channel to register, without ID.
//
// Returns nil, ErrRejectedByAPI or ErrAPIUnavailable.
func (api *APIClient) Create(ctx context.Context, candidate *Channel) error {
	found, err := api.send(ctx, http.MethodPost, api.baseURL, candidate)
	if err != nil {
		return err
	}

	if !found {
		slog.Error("channel creation not found in the api, check its address")
		return ErrAPIUnavailable
	}

	return nil
}

// Replace overwrites a channel.
//
// Parameters:
//   - ctx: request context.
//   - candidate: channel with every attribute to keep.
//
// Returns nil, ErrChannelNotFound, ErrRejectedByAPI or ErrAPIUnavailable.
func (api *APIClient) Replace(ctx context.Context, candidate *Channel) error {
	found, err := api.send(ctx, http.MethodPut, api.baseURL+"/"+url.PathEscape(candidate.ID), candidate)
	if err != nil {
		return err
	}

	if !found {
		return ErrChannelNotFound
	}

	return nil
}

// send writes a channel to the API.
//
// Parameters:
//   - ctx: request context.
//   - method: HTTP method.
//   - address: resource address.
//   - candidate: channel to send.
//
// Returns the same values as call.
func (api *APIClient) send(ctx context.Context, method, address string, candidate *Channel) (bool, error) {
	body, err := json.Marshal(ChannelRecordBuilder(*candidate).build())
	if err != nil {
		slog.Error("error encoding the channel", "channel", candidate.ID, "error", err)
		return false, ErrAPIUnavailable
	}

	return api.call(ctx, method, address, bytes.NewReader(body), &ChannelRecord{})
}

// call sends a request to the API and decodes a successful response.
//
// Parameters:
//   - ctx: request context.
//   - method: HTTP method.
//   - address: resource address.
//   - body: JSON to send, or nil.
//   - out: destination of the response.
//
// Returns false if the API answers 404, ErrRejectedByAPI if it answers 400, and
// ErrAPIUnavailable if the request fails or the response cannot be used.
func (api *APIClient) call(ctx context.Context, method, address string, body io.Reader, out any) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, method, address, body)
	if err != nil {
		slog.Error("error building the api request", "method", method, "error", err)
		return false, ErrAPIUnavailable
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := api.client.Do(req)
	if err != nil {
		slog.Error("error requesting the api", "method", method, "error", err)
		return false, ErrAPIUnavailable
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return false, nil
	}

	if resp.StatusCode == http.StatusBadRequest {
		slog.Warn("request rejected by the api", "method", method)
		return false, ErrRejectedByAPI
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		slog.Error("unexpected status from the api", "method", method, "status", resp.StatusCode)
		return false, ErrAPIUnavailable
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		slog.Error("error decoding the api response", "method", method, "error", err)
		return false, ErrAPIUnavailable
	}

	return true, nil
}
