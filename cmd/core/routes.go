package main

import (
	"net/http"

	"github.com/rodriez/RodriTV/internal/health"
)

// initRoutes registers the HTTP routes of RodriTV Core.
func initRoutes() {
	http.HandleFunc("GET /healthz", health.Handler)

	http.HandleFunc("GET /channels.m3u", channelListHandler.GetList)
	http.Handle("POST /channels/reload", sameOriginOnly(channelListHandler.Reload))
	http.HandleFunc("GET /channels/{channel_id}/index.m3u8", broadcastHandler.GetPlaylist)
	http.HandleFunc("GET /channels/{channel_id}/seg/{segment}", broadcastHandler.GetSegment)
}

// sameOriginOnly rejects the changes a browser sends from another origin, since
// Core has no authentication. Requests from other programs are accepted.
//
// Parameters:
//   - next: handler that serves the request.
//
// Returns the protected handler.
func sameOriginOnly(next http.HandlerFunc) http.Handler {
	return http.NewCrossOriginProtection().Handler(next)
}

// allowAnyOrigin lets web based players, like TV apps, read the responses.
//
// Parameters:
//   - next: handler that serves the request.
//
// Returns the handler with the CORS header.
func allowAnyOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		next.ServeHTTP(w, r)
	})
}
