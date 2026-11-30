package main

import (
	"net/http"
	"time"

	"github.com/rodriez/RodriTV/internal/channeladmin"
	"github.com/rodriez/RodriTV/web"
)

// apiTimeout limits each request to RodriTV API.
const apiTimeout = 10 * time.Second

// coreTimeout limits the request to regenerate the list. Core may first wait for
// a load in progress and then read the API itself.
const coreTimeout = 30 * time.Second

// initChannelHandler wires the channel management.
//
// Parameters:
//   - conf: Web settings.
func initChannelHandler(conf *Config) {
	apiClient = channeladmin.NewAPIClient(conf.APIURL, &http.Client{Timeout: apiTimeout})
	coreClient = channeladmin.NewCoreClient(conf.CoreURL, &http.Client{Timeout: coreTimeout})
	channelService = channeladmin.NewService(&apiClient, &coreClient)
	channelHandler = channeladmin.NewHandler(&channelService, web.Files)
}
