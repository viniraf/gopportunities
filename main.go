package main

import (
	"github.com/viniraf/gopportunities/config"
	"github.com/viniraf/gopportunities/router"
)

// @title gopportunities API
// @version 1.0
// @description REST API for registering and managing job opportunities.
// @BasePath /api/v1
// @schemes http

var (
	logger *config.Logger
)

func main() {
	logger = config.GetLogger("main")
	// Initialize Configs
	err := config.Init()
	if err != nil {
		logger.Errf("config initialization error: %v", err)
		return
	}

	// Initialize Router
	router.Initialize()
}
