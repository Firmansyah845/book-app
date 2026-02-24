package app

import (
	"github.com/Firmansyah845/book-app/internal/config"
	"github.com/Firmansyah845/book-app/internal/database"

	"github.com/rs/zerolog/log"
)

func Init() {
	config.Init()
	database.InitDB()
}

func Shutdown() {
	for name, conn := range database.DBConnection {

		sqlDB, err := conn.DB()
		if err != nil {
			log.Error().
				Err(err).
				Msg("failed to close database connection")
			continue
		}
		if err := sqlDB.Close(); err != nil {
			log.Error().
				Err(err).
				Str("database", name).
				Msg("failed to close database connection")
			continue
		}
		log.Info().
			Str("database", name).
			Msg("database connection closed")
	}
}
