// Package migrate provides functionality to run database migrations for the auth-service.
package migrate

import (
	"errors"
	"flag"

	"github.com/golang-migrate/migrate/v4"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/config"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/db"

	"go.uber.org/zap"

	// Database and source drivers.
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

const (
	commandUp   = "up"
	commandDown = "down"
)

// Run executes the database migration commands based on the provided flags.
func Run() {
	command := flag.String("command", "", "command name")
	source := flag.String("source", "file://migrations", "migration source")

	flag.Parse()

	var cfg config.DatabaseConfig

	err := config.LoadConfig("./config/.env", &cfg)
	if err != nil {
		panic(err)
	}

	dsn := db.GetMigrationDSN(cfg)

	m, err := migrate.New(
		*source,
		dsn,
	)
	if err != nil {
		panic(err)
	}

	defer func(m *migrate.Migrate) {
		err, _ := m.Close()
		if err != nil {
			panic(err)
		}
	}(m)

	commandExec(m, *command)
}

func commandExec(m *migrate.Migrate, command string) {
	switch command {
	case commandUp:
		for {
			err := m.Up()
			if err != nil {
				if errors.Is(err, migrate.ErrNoChange) {
					break
				}

				panic(err)
			}
		}

		zap.L().Info("Done")
	case commandDown:
		for {
			err := m.Down()
			if err != nil {
				if errors.Is(err, migrate.ErrNoChange) {
					break
				}

				panic(err)
			}
		}

		zap.L().Info("Done")
	default:
		panic("command not found")
	}
}
