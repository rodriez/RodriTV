package main

import (
	"net/http"
	"time"

	"github.com/rodriez/RodriTV/internal/broadcast"
	"github.com/rodriez/RodriTV/internal/channellist"
)

// sourceTimeout limits each request to a signal source.
const sourceTimeout = 10 * time.Second

// listSignals adapts the channel list to the signal source of the broadcasts.
type listSignals struct {
	list *channellist.Service
}

// Signals returns the signals of a published channel.
//
// Parameters:
//   - channelID: channel identifier.
//
// Returns the signals, or broadcast.ErrChannelNotPlayable.
func (src listSignals) Signals(channelID string) ([]broadcast.Signal, error) {
	channel, err := src.list.GetChannel(channelID)
	if err != nil {
		return nil, broadcast.ErrChannelNotPlayable
	}

	signals := make([]broadcast.Signal, len(channel.Signals))
	for i, sig := range channel.Signals {
		signals[i] = broadcast.Signal{
			URL:           sig.URL,
			Priority:      sig.Priority,
			NeedBrowser:   sig.NeedBrowser,
			NeedRefresh:   sig.NeedRefresh,
			RefreshRate:   time.Duration(sig.RefreshRateSeconds) * time.Second,
			BufferEnabled: sig.BufferEnabled,
			BufferSize:    time.Duration(sig.BufferSize) * time.Second,
		}
	}

	return signals, nil
}

// initBroadcastHandler wires the broadcasts and the available extractors, and
// starts the task that turns idle channels off.
func initBroadcastHandler() {
	// A new connection per request, so the source issues fresh credentials.
	client := &http.Client{
		Timeout:   sourceTimeout,
		Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, DisableKeepAlives: true},
	}
	hlsExtractor = broadcast.NewHLSExtractor(client, broadcast.DefaultHLSTiming())

	broadcastService = broadcast.NewService(listSignals{list: &channelListService}, broadcast.DefaultTiming(), &hlsExtractor)
	broadcastHandler = broadcast.NewHandler(&broadcastService)

	go func() {
		for now := range time.Tick(time.Minute) {
			broadcastService.StopIdle(now)
		}
	}()
}
