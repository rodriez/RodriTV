package channeladmin

import (
	"context"
	"html/template"
	"io/fs"
	"net/http"
)

// maxFormBytes limits the size of a channel form.
const maxFormBytes = 64 << 10

// listChangedEvent makes the page reload the list.
const listChangedEvent = "channels-changed"

// Handler serves RodriTV Web: the page and the HTML fragments it asks for.
type Handler struct {
	service ChannelServiceGateway
	assets  fs.FS
	views   *template.Template
}

// NewHandler creates a Handler. It panics if the templates are invalid, since
// the application cannot work without them.
//
// Parameters:
//   - service: channel management.
//   - files: web files, with the "static" and "template" folders.
//
// Returns the handler.
func NewHandler(service ChannelServiceGateway, files fs.FS) Handler {
	// It only fails on an invalid folder name, and this one is fixed.
	assets, _ := fs.Sub(files, "static")

	return Handler{
		service: service,
		assets:  assets,
		views:   template.Must(template.ParseFS(files, "template/*.html")),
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
		viewErr.write(w, h.views)
		return
	}

	ChannelListViewBuilder(channels).build().send(w, h.views, http.StatusOK)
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
		viewErr.write(w, h.views)
		return
	}

	ChannelViewBuilder(channel).build().send(w, h.views, http.StatusOK)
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
		viewErr.write(w, h.views)
		return
	}

	ChannelViewBuilder(channel).build().send(w, h.views, http.StatusOK)
}

// NewChannel responds the form to create a channel.
//
// Parameters:
//   - w: response writer.
//   - r: request.
func (h *Handler) NewChannel(w http.ResponseWriter, r *http.Request) {
	draft, err := h.service.NewChannelDraft(r.Context())
	if err != nil {
		viewErr := FromError(err)
		viewErr.write(w, h.views)
		return
	}

	ChannelFormViewBuilder(draft).build().send(w, h.views, http.StatusOK)
}

// EditChannel responds the form to edit a channel.
//
// Parameters:
//   - w: response writer.
//   - r: request, with the "channel_id" path value.
func (h *Handler) EditChannel(w http.ResponseWriter, r *http.Request) {
	channel, err := h.service.GetChannel(r.Context(), r.PathValue("channel_id"))
	if err != nil {
		viewErr := FromError(err)
		viewErr.write(w, h.views)
		return
	}

	ChannelFormViewBuilder(channel).build().send(w, h.views, http.StatusOK)
}

// CreateChannel saves a new channel. On failure only the error is responded,
// so the form keeps what was typed.
//
// Parameters:
//   - w: response writer.
//   - r: request with the channel form.
func (h *Handler) CreateChannel(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	if err := r.ParseForm(); err != nil {
		viewErr := ViewErrBadForm()
		viewErr.write(w, h.views)
		return
	}

	if err := h.service.CreateChannel(r.Context(), ChannelRequest{form: r.PostForm}.ToChannel()); err != nil {
		viewErr := FromError(err)
		viewErr.write(w, h.views)
		return
	}

	SavedView{}.send(w, h.views, http.StatusOK)
}

// UpdateChannel saves the changes of a channel. On failure only the error is
// responded, so the form keeps what was typed.
//
// Parameters:
//   - w: response writer.
//   - r: request with the channel form and the "channel_id" path value.
func (h *Handler) UpdateChannel(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	if err := r.ParseForm(); err != nil {
		viewErr := ViewErrBadForm()
		viewErr.write(w, h.views)
		return
	}

	candidate := ChannelRequest{form: r.PostForm}.ToChannel()
	candidate.ID = r.PathValue("channel_id")

	if err := h.service.UpdateChannel(r.Context(), candidate); err != nil {
		viewErr := FromError(err)
		viewErr.write(w, h.views)
		return
	}

	SavedView{}.send(w, h.views, http.StatusOK)
}

// DeleteChannel deletes a channel and responds the new list.
//
// Parameters:
//   - w: response writer.
//   - r: request, with the "channel_id" path value.
func (h *Handler) DeleteChannel(w http.ResponseWriter, r *http.Request) {
	h.reorder(w, r, h.service.DeleteChannel)
}

// MoveChannelUp moves a channel up and responds the new list.
//
// Parameters:
//   - w: response writer.
//   - r: request, with the "channel_id" path value.
func (h *Handler) MoveChannelUp(w http.ResponseWriter, r *http.Request) {
	h.reorder(w, r, h.service.MoveChannelUp)
}

// MoveChannelDown moves a channel down and responds the new list.
//
// Parameters:
//   - w: response writer.
//   - r: request, with the "channel_id" path value.
func (h *Handler) MoveChannelDown(w http.ResponseWriter, r *http.Request) {
	h.reorder(w, r, h.service.MoveChannelDown)
}

// reorder runs a change that may affect several channels and responds the whole
// list. A failure can leave it half done, so the page is also told to reload the
// list once the error is shown.
//
// Parameters:
//   - w: response writer.
//   - r: request, with the "channel_id" path value.
//   - change: use case to run.
func (h *Handler) reorder(w http.ResponseWriter, r *http.Request, change func(context.Context, string) error) {
	if err := change(r.Context(), r.PathValue("channel_id")); err != nil {
		w.Header().Set("HX-Trigger-After-Settle", listChangedEvent)
		viewErr := FromError(err)
		viewErr.write(w, h.views)
		return
	}

	h.ListChannels(w, r)
}

// ReloadList makes Core regenerate its channel list and responds the notice of
// the result.
//
// Parameters:
//   - w: response writer.
//   - r: request.
func (h *Handler) ReloadList(w http.ResponseWriter, r *http.Request) {
	if err := h.service.ReloadList(r.Context()); err != nil {
		viewErr := FromError(err)
		viewErr.write(w, h.views)
		return
	}

	ReloadedView{}.send(w, h.views, http.StatusOK)
}

// ForbiddenOrigin responds to a request sent by another site.
//
// Parameters:
//   - w: response writer.
//   - r: rejected request.
func (h *Handler) ForbiddenOrigin(w http.ResponseWriter, r *http.Request) {
	viewErr := ViewError{Status: http.StatusForbidden, Message: "Petición rechazada: viene de otro origen."}
	viewErr.write(w, h.views)
}
