package config_test

import (
	"os"
	"path"
	"testing"

	"github.com/stretchr/testify/require"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/config"
)

type testConfig struct {
	ENV string `env:"ENV" env-required:"true"`
}

func TestLoadConfig(t *testing.T) {
	var cfg testConfig
	os.Setenv("ENV", "test")
	err := config.LoadConfig("", &cfg)

	os.Unsetenv("ENV")

	require.NoError(t, err)
	require.Equal(t, "test", cfg.ENV)
}

func TestLoadConfigError(t *testing.T) {
	var cfg testConfig
	err := config.LoadConfig("", &cfg)

	require.Error(t, err)
}

func TestLoadFromFile(t *testing.T) {
	dir := path.Join(t.TempDir(), "config.env")

	err := os.WriteFile(dir, []byte("ENV=test"), 0o644)
	require.NoError(t, err)

	var cfg testConfig
	err = config.LoadConfig(dir, &cfg)
	require.NoError(t, err)
	require.Equal(t, "test", cfg.ENV)
}

func TestLoadFromFileError(t *testing.T) {
	var cfg testConfig
	err := config.LoadConfig("invalid/path", &cfg)
	require.Error(t, err)
}
