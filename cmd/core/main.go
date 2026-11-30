package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/rodriez/RodriTV/internal/broadcast"
	"github.com/rodriez/RodriTV/internal/channellist"
)

var (
	conf               Config
	channelSource      channellist.APIChannelSource
	channelStore       channellist.FileChannelStore
	channelListService channellist.Service
	channelListHandler channellist.Handler
	hlsExtractor       broadcast.HLSExtractor
	broadcastService   broadcast.Service
	broadcastHandler   broadcast.Handler
)

func main() {
	ctx := context.Background()

	initConfig()
	initChannelListHandler(ctx, &conf)
	initBroadcastHandler()
	initRoutes()

	fmt.Println("Initializing RodriTV core server...")

	log.Fatal(http.ListenAndServe(":9291", allowAnyOrigin(http.DefaultServeMux)))
}
