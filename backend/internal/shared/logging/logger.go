package logging

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
)

// New builds a zerolog logger that never pretty-prints secrets by default.
func New(appEnv string) zerolog.Logger {
	zerolog.TimeFieldFormat = time.RFC3339

	var writer io.Writer = os.Stdout
	if appEnv == "local" || appEnv == "development" || appEnv == "dev" {
		writer = zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
	}

	return zerolog.New(writer).With().
		Timestamp().
		Str("service", "sneakvault-backend").
		Str("env", appEnv).
		Logger()
}
