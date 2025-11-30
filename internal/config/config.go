package config

import "github.com/ilyakaznacheev/cleanenv"

type AuthServiceConfig struct {
	Postgres DatabaseConfig
	Redis    RedisConfig
}

type DatabaseConfig struct {
	Host     string `env:"POSTGRES_HOST"     env-required:"true"`
	Port     string `env:"POSTGRES_PORT"     env-required:"true"`
	User     string `env:"POSTGRES_USER"     env-required:"true"`
	Password string `env:"POSTGRES_PASSWORD" env-required:"true"`
	DBName   string `env:"POSTGRES_DB"       env-required:"true"`
}

type RedisConfig struct {
	Host string `env:"REDIS_HOST"     env-required:"true"`
	Port string `env:"REDIS_PORT"     env-required:"true"`
}

func LoadConfig(path string, cfg any) error {
	var err error

	if path == "" {
		err = cleanenv.ReadEnv(cfg)
	} else {
		err = cleanenv.ReadConfig(path, cfg)
	}

	return err
}
