package utils

import (
	"go.uber.org/zap"
)

var Logger *zap.Logger

func InitLogger() {
	var err error

	Logger, err = zap.NewProduction()

	if err != nil {
		panic(err)
	}
}

// L returns the global logger, or a no-op logger when InitLogger was not
// called (for example in unit tests).
func L() *zap.Logger {
	if Logger == nil {
		return zap.NewNop()
	}
	return Logger
}
