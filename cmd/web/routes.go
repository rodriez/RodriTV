package main

import (
	"net/http"

	"github.com/rodriez/RodriTV/internal/health"
)

// contentSecurityPolicy only allows the scripts and styles of the application.
// Channel logos are images from anywhere.
const contentSecurityPolicy = "default-src 'self'; img-src * data:; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// initRoutes registers the HTTP routes of RodriTV Web.
func initRoutes() {
	http.HandleFunc("GET /healthz", health.Handler)

	http.HandleFunc("GET /{$}", channelHandler.GetPage)
	http.HandleFunc("GET /static/{file}", channelHandler.GetAsset)

	http.HandleFunc("GET /channels", channelHandler.ListChannels)
	http.HandleFunc("GET /channels/new", channelHandler.NewChannel)
	http.HandleFunc("POST /channels", channelHandler.CreateChannel)
	http.HandleFunc("GET /channels/{channel_id}/edit", channelHandler.EditChannel)
	http.HandleFunc("PUT /channels/{channel_id}", channelHandler.UpdateChannel)
	http.HandleFunc("POST /channels/{channel_id}/delete", channelHandler.DeleteChannel)
	http.HandleFunc("POST /channels/{channel_id}/up", channelHandler.MoveChannelUp)
	http.HandleFunc("POST /channels/{channel_id}/down", channelHandler.MoveChannelDown)
	http.HandleFunc("POST /channels/{channel_id}/activate", channelHandler.ActivateChannel)
	http.HandleFunc("POST /channels/{channel_id}/pause", channelHandler.PauseChannel)
	http.HandleFunc("POST /list/reload", channelHandler.ReloadList)
}

// secure rejects changes requested by other sites, since there is no
// authentication, and restricts what the page can load.
//
// Parameters:
//   - next: handler that serves the request.
//   - deny: handler that responds a rejected request.
//
// Returns the protected handler.
func secure(next http.Handler, deny http.HandlerFunc) http.Handler {
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(deny)
	protected := protection.Handler(next)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", contentSecurityPolicy)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		protected.ServeHTTP(w, r)
	})
}
