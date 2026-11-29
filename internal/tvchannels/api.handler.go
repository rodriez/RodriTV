package tvchannels

import (
	"encoding/json"
	"net/http"
)

// Handler exposes the TV channel HTTP endpoints,
// delegating the business logic to a TvChannelServiceGateway.
type Handler struct {
	service TvChannelServiceGateway
}

// NewHandler creates a new Handler instance.
// It receives the service, the TvChannelServiceGateway implementation to use.
// It returns the initialized Handler.
func NewHandler(service TvChannelServiceGateway) Handler {
	return Handler{
		service: service,
	}
}

// AddChannel handles the HTTP request to create a channel.
// It receives w, the http.ResponseWriter to write the response to, and r,
// the HTTP request with the channel as JSON in the body.
// It responds 201 with the created channel or a JSON error if the request is invalid.
func (h *Handler) AddChannel(w http.ResponseWriter, r *http.Request) {
	var req TvChannelRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apiErr := ApiErrBadRequest("invalid or malformed json", err.Error())
		apiErr.write(w)
		return
	}

	createdChannel, err := h.service.AddChannel(r.Context(), req.ToChannel())
	if err != nil {
		apiErr := FromError(err)
		apiErr.write(w)
		return
	}

	TvChannelResponseBuilder(createdChannel).build().send(w, http.StatusCreated)
}

// GetChannelByID handles the HTTP request to fetch a channel by ID.
// It receives w, the http.ResponseWriter to write the response to, and r,
// the HTTP request which must include the "channel_id" path value.
// It responds 200 with the channel or a JSON error if it does not exist.
func (h *Handler) GetChannelByID(w http.ResponseWriter, r *http.Request) {
	channelID := r.PathValue("channel_id")

	existingChannel, err := h.service.GetChannel(r.Context(), channelID)
	if err != nil {
		apiErr := FromError(err)
		apiErr.write(w)
		return
	}

	TvChannelResponseBuilder(existingChannel).build().send(w, http.StatusOK)
}

// ReplaceChannel handles the HTTP request to replace a channel.
// It receives w, the http.ResponseWriter to write the response to, and r,
// the HTTP request with the new data in the body and the "channel_id" path value.
// It responds 200 with the updated channel or a JSON error.
func (h *Handler) ReplaceChannel(w http.ResponseWriter, r *http.Request) {
	var req TvChannelRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apiErr := ApiErrBadRequest("invalid or malformed json", err.Error())
		apiErr.write(w)
		return
	}

	req.ID = r.PathValue("channel_id")

	replacedChannel, err := h.service.ReplaceChannel(r.Context(), req.ToChannel())
	if err != nil {
		apiErr := FromError(err)
		apiErr.write(w)
		return
	}

	TvChannelResponseBuilder(replacedChannel).build().send(w, http.StatusOK)
}

// DeleteChannel handles the HTTP request to delete a channel.
// It receives w, the http.ResponseWriter to write the response to, and r,
// the HTTP request which must include the "channel_id" path value.
// It responds 200 with the deleted channel or a JSON error if it does not exist.
func (h *Handler) DeleteChannel(w http.ResponseWriter, r *http.Request) {
	channelID := r.PathValue("channel_id")

	deletedChannel, err := h.service.DeleteChannel(r.Context(), channelID)
	if err != nil {
		apiErr := FromError(err)
		apiErr.write(w)
		return
	}

	TvChannelResponseBuilder(deletedChannel).build().send(w, http.StatusOK)
}

// ListChannels handles the HTTP request to list all channels.
// It receives w, the http.ResponseWriter to write the response to, and r, the HTTP request.
// It responds 200 with the list of channels or a JSON error.
func (h *Handler) ListChannels(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.ListChannels(r.Context())
	if err != nil {
		apiErr := FromError(err)
		apiErr.write(w)
		return
	}

	TvChannelListResponseBuilder(list).build().send(w, http.StatusOK)
}
