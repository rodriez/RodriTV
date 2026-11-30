package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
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

// listPath is the file that keeps the published list, under the home folder of
// the user. It stops the program if that folder is unknown.
//
// Returns the path.
func listPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("home folder is required to keep the channel list: %v", err)
	}

	return filepath.Join(home, ".cache", "playlist.json")
}

// initChannelListHandler wires the channel list and loads it in the background,
// so Core starts at once. The list of a previous run is published until an
// attempt succeeds, and until Core restarts if all of them fail.
//
// Parameters:
//   - ctx: context of the initial load.
//   - conf: Core settings.
func initChannelListHandler(ctx context.Context, conf *Config) {
	channelSource = channellist.NewAPIChannelSource(conf.APIURL, &http.Client{Timeout: apiTimeout})
	channelStore = channellist.NewFileChannelStore(listPath())
	channelListService = channellist.NewService(&channelSource, &channelStore)
	channelListHandler = channellist.NewHandler(&channelListService)

	go func() {
		if err := channelListService.LoadWithRetry(ctx, loadAttempts, loadRetryDelay); err != nil {
			slog.Error("giving up loading the channel list, restart Core to try again", "error", err)
		}
	}()
}
