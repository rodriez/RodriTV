package main

import (
	"log"
	"os"
)

// Config holds the settings of RodriTV Web.
type Config struct {
	APIURL  string
	CoreURL string
}

// initConfig reads the settings from the environment and stops the program if a
// required one is missing.
func initConfig() {
	conf = Config{
		APIURL:  os.Getenv("API_URL"),
		CoreURL: os.Getenv("CORE_URL"),
	}

	if conf.APIURL == "" {
		log.Fatalf("API_URL is required")
	}
	if conf.CoreURL == "" {
		log.Fatalf("CORE_URL is required")
	}
}
