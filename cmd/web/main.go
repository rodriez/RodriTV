package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/rodriez/RodriTV/internal/channeladmin"
)

var (
	conf           Config
	apiClient      channeladmin.APIClient
	coreClient     channeladmin.CoreClient
	channelService channeladmin.Service
	channelHandler channeladmin.Handler
)

func main() {
	initConfig()
	initChannelHandler(&conf)
	initRoutes()

	fmt.Println("Initializing RodriTV web server...")

	log.Fatal(http.ListenAndServe(":9292", secure(http.DefaultServeMux, channelHandler.ForbiddenOrigin)))
}
