package channellist

import "net/http"

// Handler serves the channel list.
type Handler struct {
	service ChannelListServiceGateway
}

// NewHandler creates a Handler.
//
// Parameters:
//   - service: provider of the channel list.
//
// Returns the handler.
func NewHandler(service ChannelListServiceGateway) Handler {
	return Handler{
		service: service,
	}
}

// GetList responds the .m3u list, or 404 if there is no list.
//
// Parameters:
//   - w: response writer.
//   - r: request; its host is used to build the channel addresses.
func (h *Handler) GetList(w http.ResponseWriter, r *http.Request) {
	channels, err := h.service.ListChannels()
	if err != nil {
		apiErr := FromError(err)
		apiErr.write(w)
		return
	}

	M3UResponseBuilder{Host: r.Host, Channels: channels}.build().send(w, http.StatusOK)
}
