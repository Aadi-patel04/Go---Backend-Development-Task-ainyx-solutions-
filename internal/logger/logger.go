// internal/logger/logger.go

package logger

import "go.uber.org/zap"

// Log is the global Zap logger used across all packages
var Log *zap.Logger

func Init() {
	var err error
	Log, err = zap.NewProduction() // structured JSON logs
	if err != nil {
		panic("failed to initialise zap logger: " + err.Error())
	}
}
