package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/rodriez/RodriTV/internal/channellist"
)

var (
	conf               Config
	channelSource      channellist.APIChannelSource
	channelListService channellist.Service
	channelListHandler channellist.Handler
)

func main() {
	ctx := context.Background()

	initConfig()
	initChannelListHandler(ctx, &conf)
	initRoutes()

	fmt.Println("Initializing RodriTV core server...")

	log.Fatal(http.ListenAndServe(":9291", nil))
}
