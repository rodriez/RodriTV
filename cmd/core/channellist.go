package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/rodriez/RodriTV/internal/channellist"
)

const (
	// apiTimeout limits each request to RodriTV API.
	apiTimeout = 10 * time.Second
	// loadAttempts and loadRetryDelay rule the initial load of the channel list.
	loadAttempts   = 5
	loadRetryDelay = 5 * time.Minute
)

// initChannelListHandler wires the channel list and loads it in the background,
// so Core starts at once. There is no list until an attempt succeeds, and none
// until Core restarts if all of them fail.
//
// Parameters:
//   - ctx: context of the initial load.
//   - conf: Core settings.
func initChannelListHandler(ctx context.Context, conf *Config) {
	channelSource = channellist.NewAPIChannelSource(conf.APIURL, &http.Client{Timeout: apiTimeout})
	channelListService = channellist.NewService(&channelSource)
	channelListHandler = channellist.NewHandler(&channelListService)

	go func() {
		if err := channelListService.LoadWithRetry(ctx, loadAttempts, loadRetryDelay); err != nil {
			slog.Error("giving up loading the channel list, restart Core to try again", "error", err)
		}
	}()
}
