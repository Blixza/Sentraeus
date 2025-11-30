package migrate

import (
	"errors"
	"flag"
	"fmt"
	"net"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"gitlab.crja72.ru/11-go/sentraeus/internal/config"
)

const authService = "authservice"

const (
	commandUp   = "up"
	commandDown = "down"
)

func GetDSN(databaseConfig config.DatabaseConfig) string {
	return fmt.Sprintf("pgx5://%s:%s@%s/%s?sslmode=disable",
		databaseConfig.User,
		databaseConfig.Password,
		net.JoinHostPort(databaseConfig.Host, databaseConfig.Port),
		databaseConfig.DBName,
	)
}

func Run() {
	path := flag.String("config", "", "path to config file")
	service := flag.String("service", "", "service name")
	command := flag.String("command", "", "command name")
	source := flag.String("source", "", "source of migrations")
	flag.Parse()

	if *service == authService {
		var cfg config.AuthServiceConfig
		err := config.LoadConfig(*path, &cfg)
		if err != nil {
			panic(err)
		}

		dsn := GetDSN(cfg.Postgres)

		m, err := migrate.New(
			fmt.Sprintf("file://%s", *source),
			dsn)
		if err != nil {
			panic(err)
		}

		defer func(m *migrate.Migrate) {
			err, _ := m.Close()
			if err != nil {
				panic(err)
			}
		}(m)

		switch *command {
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
			fmt.Println("Done")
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
			fmt.Println("Done")
		default:
			panic("command not found")
		}
	} else {
		panic("service not found")
	}
}
