package channeladmin

import (
	"bytes"
	"html/template"
	"log/slog"
	"net/http"
)

// ChannelView is a channel as shown on screen. It leaves the signals out, since
// their URLs carry credentials.
type ChannelView struct {
	ID           string
	Name         string
	Logo         string
	ListPosition int
	Active       bool
}

// send writes the HTML fragment of the channel.
// It receives w, the http.ResponseWriter to write to, views, the templates, and
// status, the HTTP status code to send.
func (view ChannelView) send(w http.ResponseWriter, views *template.Template, status int) {
	sendHTML(w, views, status, "channel", view)
}

// ChannelViewBuilder converts a domain Channel into its view.
type ChannelViewBuilder Channel

// build creates the view of the channel.
// It returns the resulting ChannelView.
func (builder ChannelViewBuilder) build() ChannelView {
	return ChannelView{
		ID:           builder.ID,
		Name:         builder.Name,
		Logo:         builder.Logo,
		ListPosition: builder.ListPosition,
		Active:       builder.Status == ChannelStatusActive,
	}
}

// ChannelListView is the list of channels shown on screen.
type ChannelListView []ChannelView

// send writes the HTML fragment of the list.
// It receives w, the http.ResponseWriter to write to, views, the templates, and
// status, the HTTP status code to send.
func (view ChannelListView) send(w http.ResponseWriter, views *template.Template, status int) {
	sendHTML(w, views, status, "channel-list", view)
}

// ChannelListViewBuilder converts domain channels into the list view.
type ChannelListViewBuilder []Channel

// build creates the view of the list.
// It returns the resulting ChannelListView.
func (builder ChannelListViewBuilder) build() ChannelListView {
	list := make(ChannelListView, len(builder))
	for i, channel := range builder {
		list[i] = ChannelViewBuilder(channel).build()
	}

	return list
}

// sendHTML renders a template as the response. It is only used by the send and
// write methods of the views.
//
// Parameters:
//   - w: response writer.
//   - views: parsed templates.
//   - status: HTTP status code.
//   - name: template to render.
//   - data: values of the template.
func sendHTML(w http.ResponseWriter, views *template.Template, status int, name string, data any) {
	var body bytes.Buffer
	if err := views.ExecuteTemplate(&body, name, data); err != nil {
		slog.Error("error rendering the view", "view", name, "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = body.WriteTo(w)
}
