package main

import (
	"gocommunity.io/logger"
)

func main() {
	log := logger.New(logger.WithLevel(logger.DebugLevel))

	log.Debug("debug message: count=%d", 42)
	log.Info("application started")
	log.Warn("disk usage at %d%%", 85)
	log.Error("failed to connect: %s", "timeout")
}
