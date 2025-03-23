package main

import (
	"golang-test/config"
	"golang-test/internal/api"
)

func main() {
	config.LoadConfig()
	api.StartServer()
}
