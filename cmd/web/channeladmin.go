package main

import (
	"net/http"
	"time"

	"github.com/rodriez/RodriTV/internal/channeladmin"
	"github.com/rodriez/RodriTV/web"
)

// apiTimeout limits each request to RodriTV API.
const apiTimeout = 10 * time.Second

// initChannelHandler wires the channel management.
//
// Parameters:
//   - conf: Web settings.
func initChannelHandler(conf *Config) {
	apiClient = channeladmin.NewAPIClient(conf.APIURL, &http.Client{Timeout: apiTimeout})
	channelService = channeladmin.NewService(&apiClient)
	channelHandler = channeladmin.NewHandler(&channelService, web.Files)
}
