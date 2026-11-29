package broadcast

import (
	"net/http"
	"strconv"
	"strings"
)

// Handler serves the broadcasts.
type Handler struct {
	service BroadcastServiceGateway
}

// NewHandler creates a Handler.
//
// Parameters:
//   - service: provider of the broadcasts.
//
// Returns the handler.
func NewHandler(service BroadcastServiceGateway) Handler {
	return Handler{
		service: service,
	}
}

// GetPlaylist responds the .m3u8 of the channel in the channel_id path value.
//
// Parameters:
//   - w: response writer.
//   - r: request.
func (h *Handler) GetPlaylist(w http.ResponseWriter, r *http.Request) {
	window, err := h.service.Window(r.Context(), r.PathValue("channel_id"))
	if err != nil {
		apiErr := FromError(err)
		apiErr.write(w)
		return
	}

	PlaylistResponseBuilder(window).build().send(w, http.StatusOK)
}

// GetSegment responds the segment named by the segment path value ("12.ts").
//
// Parameters:
//   - w: response writer.
//   - r: request.
func (h *Handler) GetSegment(w http.ResponseWriter, r *http.Request) {
	number, _, _ := strings.Cut(r.PathValue("segment"), ".")
	seq, err := strconv.ParseInt(number, 10, 64)
	if err != nil {
		apiErr := FromError(ErrSegmentNotFound)
		apiErr.write(w)
		return
	}

	segment, err := h.service.Segment(r.PathValue("channel_id"), seq)
	if err != nil {
		apiErr := FromError(err)
		apiErr.write(w)
		return
	}

	SegmentResponse(segment).send(w, http.StatusOK)
}
