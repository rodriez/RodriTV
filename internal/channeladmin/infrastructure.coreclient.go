package channeladmin

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
)

// CoreClient asks RodriTV Core to regenerate its channel list.
type CoreClient struct {
	reloadURL string
	client    *http.Client
}

// NewCoreClient creates a CoreClient.
//
// Parameters:
//   - baseURL: address of RodriTV Core, without the resource path.
//   - client: HTTP client, which defines the request timeout.
//
// Returns the client.
func NewCoreClient(baseURL string, client *http.Client) CoreClient {
	return CoreClient{
		reloadURL: strings.TrimRight(baseURL, "/") + "/channels/reload",
		client:    client,
	}
}

// Reload asks Core to regenerate its channel list.
//
// Parameters:
//   - ctx: request context.
//
// Returns nil, ErrListNotReloaded if Core could not update it, or
// ErrCoreUnavailable if the request fails or the response cannot be used.
func (core *CoreClient) Reload(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, core.reloadURL, nil)
	if err != nil {
		slog.Error("error building the core request", "error", err)
		return ErrCoreUnavailable
	}

	resp, err := core.client.Do(req)
	if err != nil {
		slog.Error("error requesting core", "error", err)
		return ErrCoreUnavailable
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		slog.Error("unexpected status from core", "status", resp.StatusCode)
		return ErrCoreUnavailable
	}

	// A missing field must not pass as a list that was not updated.
	var result struct {
		Updated *bool `json:"updated"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil || result.Updated == nil {
		slog.Error("error decoding the core response", "error", err)
		return ErrCoreUnavailable
	}

	if !*result.Updated {
		return ErrListNotReloaded
	}

	return nil
}
