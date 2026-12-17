package logger

import (
	"os"
	"time"
	"github.com/chubbystrings/go-ecormerce-api/internal/config"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func New(cfg *config.Config) zerolog.Logger {
	zerolog.TimeFieldFormat = time.RFC3339

    if cfg.Server.GINMode != "release" {
        log.Logger = log.Output(zerolog.ConsoleWriter{
            Out:        os.Stdout,
            TimeFormat: time.RFC3339,
        })
    }

	return log.Logger
}