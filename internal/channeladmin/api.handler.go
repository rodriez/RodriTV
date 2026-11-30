package channeladmin

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed static
var staticFiles embed.FS

// Handler serves RodriTV Web: the page and the HTML fragments it asks for.
type Handler struct {
	service ChannelServiceGateway
	assets  fs.FS
}

// NewHandler creates a Handler.
//
// Parameters:
//   - service: channel management.
//
// Returns the handler.
func NewHandler(service ChannelServiceGateway) Handler {
	// It only fails on an invalid folder name, and this one is fixed.
	assets, _ := fs.Sub(staticFiles, "static")

	return Handler{
		service: service,
		assets:  assets,
	}
}

// GetPage responds the single page of the application.
//
// Parameters:
//   - w: response writer.
//   - r: request.
func (h *Handler) GetPage(w http.ResponseWriter, r *http.Request) {
	http.ServeFileFS(w, r, h.assets, "index.html")
}

// GetAsset responds a script or style sheet of the page.
//
// Parameters:
//   - w: response writer.
//   - r: request, with the file name in the "file" path value.
func (h *Handler) GetAsset(w http.ResponseWriter, r *http.Request) {
	http.ServeFileFS(w, r, h.assets, r.PathValue("file"))
}

// ListChannels responds the list of channels.
//
// Parameters:
//   - w: response writer.
//   - r: request.
func (h *Handler) ListChannels(w http.ResponseWriter, r *http.Request) {
	channels, err := h.service.ListChannels(r.Context())
	if err != nil {
		viewErr := FromError(err)
		viewErr.write(w)
		return
	}

	ChannelListViewBuilder(channels).build().send(w, http.StatusOK)
}

// ActivateChannel activates a channel and responds its new view.
//
// Parameters:
//   - w: response writer.
//   - r: request, with the "channel_id" path value.
func (h *Handler) ActivateChannel(w http.ResponseWriter, r *http.Request) {
	channel, err := h.service.ActivateChannel(r.Context(), r.PathValue("channel_id"))
	if err != nil {
		viewErr := FromError(err)
		viewErr.write(w)
		return
	}

	ChannelViewBuilder(channel).build().send(w, http.StatusOK)
}

// PauseChannel pauses a channel and responds its new view.
//
// Parameters:
//   - w: response writer.
//   - r: request, with the "channel_id" path value.
func (h *Handler) PauseChannel(w http.ResponseWriter, r *http.Request) {
	channel, err := h.service.PauseChannel(r.Context(), r.PathValue("channel_id"))
	if err != nil {
		viewErr := FromError(err)
		viewErr.write(w)
		return
	}

	ChannelViewBuilder(channel).build().send(w, http.StatusOK)
}
