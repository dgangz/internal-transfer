package logger

import (
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var Logger zerolog.Logger

// InitLogger initializes the global logger
func InitLogger() {
	// Set global log level
	zerolog.SetGlobalLevel(zerolog.InfoLevel)

	// Use console writer for development (pretty print)
	// In production, you can switch to JSON output
	output := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: "2006-01-02 15:04:05"}

	Logger = zerolog.New(output).
		With().
		Timestamp().
		Caller().
		Logger()

	// Set as global logger
	log.Logger = Logger
}

// GetLogger returns the global logger
func GetLogger() *zerolog.Logger {
	return &Logger
}
