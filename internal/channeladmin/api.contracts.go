package channeladmin

import (
	"bytes"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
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

// ChannelRequest is the channel form sent by the page.
type ChannelRequest struct {
	form url.Values
}

// ToChannel converts the form into a domain Channel. Numbers that cannot be
// read take an invalid value, so the domain rejects them.
// It returns the resulting Channel.
func (req ChannelRequest) ToChannel() Channel {
	channel := Channel{
		Name:         req.text("name"),
		Logo:         req.text("logo"),
		ListPosition: req.number("listPosition"),
		Status:       ChannelStatus(req.text("status")),
	}

	// Reading one more than allowed lets the domain reject the excess.
	for i := range maxSignals + 1 {
		field := "signals." + strconv.Itoa(i) + "."
		if !req.form.Has(field + "url") {
			break
		}

		sig := Signal{
			URL:           req.text(field + "url"),
			Priority:      req.number(field + "priority"),
			NeedBrowser:   req.form.Has(field + "needBrowser"),
			NeedRefresh:   req.form.Has(field + "needRefresh"),
			BufferEnabled: req.form.Has(field + "bufferEnabled"),
		}
		if sig.NeedRefresh {
			sig.RefreshRateSeconds = req.number(field + "refreshRateSeconds")
		}
		if sig.BufferEnabled {
			sig.BufferSize = req.number(field + "bufferSize")
		}

		channel.Signals = append(channel.Signals, sig)
	}

	return channel
}

// text reads a field without surrounding spaces.
// It receives name, the field name, and returns its value.
func (req ChannelRequest) text(name string) string {
	return strings.TrimSpace(req.form.Get(name))
}

// number reads a numeric field.
// It receives name, the field name, and returns its value, or -1 if it is not a
// number.
func (req ChannelRequest) number(name string) int {
	value, err := strconv.Atoi(req.text(name))
	if err != nil {
		return -1
	}

	return value
}

// SignalView is a signal in the channel form.
type SignalView struct {
	Index  int
	Number int
	Signal
}

// ChannelFormView is the form to create or edit a channel. It shows the signal
// URLs, which is the only way to edit them.
type ChannelFormView struct {
	ID           string
	Name         string
	Logo         string
	ListPosition int
	Active       bool
	Signals      []SignalView
	// Blank is the signal the page copies to add one.
	Blank SignalView
}

// send writes the HTML fragment of the form.
// It receives w, the http.ResponseWriter to write to, views, the templates, and
// status, the HTTP status code to send.
func (view ChannelFormView) send(w http.ResponseWriter, views *template.Template, status int) {
	sendHTML(w, views, status, "channel-form", view)
}

// ChannelFormViewBuilder converts a domain Channel into its form. A Channel
// without ID gives the form to create one.
type ChannelFormViewBuilder Channel

// build creates the form of the channel.
// It returns the resulting ChannelFormView.
func (builder ChannelFormViewBuilder) build() ChannelFormView {
	signals := make([]SignalView, len(builder.Signals))
	for i, sig := range builder.Signals {
		signals[i] = SignalView{Index: i, Number: i + 1, Signal: sig}
	}

	return ChannelFormView{
		ID:           builder.ID,
		Name:         builder.Name,
		Logo:         builder.Logo,
		ListPosition: builder.ListPosition,
		Active:       builder.Status == ChannelStatusActive,
		Signals:      signals,
		Blank:        SignalView{Number: 1},
	}
}

// SavedView replaces the form after saving: it makes the page ask for the list
// again, so a failure listing does not look like a failure saving.
type SavedView struct{}

// send writes the HTML fragment.
// It receives w, the http.ResponseWriter to write to, views, the templates, and
// status, the HTTP status code to send.
func (view SavedView) send(w http.ResponseWriter, views *template.Template, status int) {
	sendHTML(w, views, status, "saved", view)
}

// ReloadedView tells the administrator the list was regenerated.
type ReloadedView struct{}

// send writes the HTML fragment.
// It receives w, the http.ResponseWriter to write to, views, the templates, and
// status, the HTTP status code to send.
func (view ReloadedView) send(w http.ResponseWriter, views *template.Template, status int) {
	sendHTML(w, views, status, "reloaded", view)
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
