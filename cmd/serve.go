package cmd

import (
	"context"
	"os"

	"github.com/Firmansyah845/book-app/cmd/app"
	"github.com/Firmansyah845/book-app/database/migration"
	"github.com/Firmansyah845/book-app/database/seeder"
	"github.com/Firmansyah845/book-app/internal/database"

	"github.com/rs/zerolog/log"
)

func StartServer() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	s := app.New()
	s.Start(ctx, cancel)

	<-ctx.Done()

	log.Info().Msg("all servers stopped")

	if err := ctx.Err(); err != nil && err != context.Canceled {
		log.Error().Err(err).Msg("server stopped due to unexpected error")
		os.Exit(1)
	}

	os.Exit(0)
}

func RunMigrate() {
	conn := database.DBConnection[database.PostgresDb]
	if err := migration.Run(conn); err != nil {
		log.Error().Err(err).Msg("migration failed")
	}
	log.Info().Msg("Migration completed successfully")
}

func RunSeed() {
	conn := database.DBConnection[database.PostgresDb]
	if err := seeder.Run(conn); err != nil {
		log.Error().Err(err).Msg("seed failed")
	}
	log.Info().Msg("Seed completed successfully")
}
