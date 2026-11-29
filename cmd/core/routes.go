package main

import (
	"net/http"

	"github.com/rodriez/RodriTV/internal/health"
)

// initRoutes registers the HTTP routes of RodriTV Core.
func initRoutes() {
	http.HandleFunc("GET /healthz", health.Handler)

	http.HandleFunc("GET /channels.m3u", channelListHandler.GetList)
}
