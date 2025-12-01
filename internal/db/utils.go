package db

import (
	"fmt"
	"net"

	"gitlab.crja72.ru/11-go/sentraeus/internal/config"
)

func GetDSN(databaseConfig config.DatabaseConfig) string {
	return fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		databaseConfig.User,
		databaseConfig.Password,
		net.JoinHostPort(databaseConfig.Host, databaseConfig.Port),
		databaseConfig.DBName,
	)
}

func GetMigrationDSN(databaseConfig config.DatabaseConfig) string {
	return fmt.Sprintf("pgx5://%s:%s@%s/%s?sslmode=disable",
		databaseConfig.User,
		databaseConfig.Password,
		net.JoinHostPort(databaseConfig.Host, databaseConfig.Port),
		databaseConfig.DBName,
	)
}
