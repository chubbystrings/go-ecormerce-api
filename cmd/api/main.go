package main

import (
	"github.com/chubbystrings/go-ecormerce-api/internal/config"
	"github.com/chubbystrings/go-ecormerce-api/internal/database"
	"github.com/chubbystrings/go-ecormerce-api/internal/logger"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	log := logger.New(cfg)

	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load config")
	}

	db, err := database.New(cfg.Database)

	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load database")
	}

	mainDB, err := db.DB()

	if err != nil {
		log.Fatal().Err(err).Msg("Failed to get database connection")
	}

	defer func() {

		if err := mainDB.Close(); err != nil {
			log.Error().Err(err).Msg("Failed to close database connection")
		}
	}()

	gin.SetMode(cfg.Server.GINMode)

	log.Info().Msg("Starting server")

}
