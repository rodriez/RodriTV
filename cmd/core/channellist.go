package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/rodriez/RodriTV/internal/channellist"
)

// apiTimeout limits how long the startup waits for RodriTV API.
const apiTimeout = 10 * time.Second

// initChannelListHandler wires the channel list and loads it once. If the API
// is not available Core starts anyway, without a list and without retrying.
//
// Parameters:
//   - ctx: context of the initial load.
//   - conf: Core settings.
func initChannelListHandler(ctx context.Context, conf *Config) {
	channelSource = channellist.NewAPIChannelSource(conf.APIURL, &http.Client{Timeout: apiTimeout})
	channelListService = channellist.NewService(&channelSource)
	channelListHandler = channellist.NewHandler(&channelListService)

	if err := channelListService.Load(ctx); err != nil {
		slog.Warn("starting without a channel list", "error", err)
	}
}
