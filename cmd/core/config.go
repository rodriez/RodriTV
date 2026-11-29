package main

import (
	"log"
	"os"
)

// Config holds the settings of RodriTV Core.
type Config struct {
	APIURL string
}

// initConfig reads the settings from the environment and stops the program if a
// required one is missing.
func initConfig() {
	conf = Config{
		APIURL: os.Getenv("API_URL"),
	}

	if conf.APIURL == "" {
		log.Fatalf("API_URL is required")
	}
}
