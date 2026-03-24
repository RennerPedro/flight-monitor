package main

import (
	"github.com/RennerPedro/flight-monitor/config"
	"github.com/RennerPedro/flight-monitor/router"
)

var (
	logger *config.Logger
)

func main() {
	logger = config.GetLogger("main")
	config.GetExampleEnv()
	// initialize configs
	err := config.Init()
	if err != nil {
		logger.Errorf("config initialization error: %v", err)
		return
	}

	//chama router
	router.Initialize()
}
