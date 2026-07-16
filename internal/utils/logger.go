package utils

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Log *zap.Logger

// InitLogger initialises a Zap logger. In production it uses JSON encoding;
// in development it uses a human-readable console encoder.
func InitLogger(env string) {
	var cfg zap.Config

	if env == "production" {
		cfg = zap.NewProductionConfig()
	} else {
		cfg = zap.NewDevelopmentConfig()
		cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	logger, err := cfg.Build()
	if err != nil {
		// Fallback to stderr and exit — logger is critical infrastructure.
		zap.NewNop().Sugar().Errorf("failed to initialise logger: %v", err)
		os.Exit(1)
	}

	Log = logger
	zap.ReplaceGlobals(logger)
}

// Sync flushes any buffered log entries. Call this on application shutdown.
func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
