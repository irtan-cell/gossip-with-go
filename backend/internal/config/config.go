package config

import (
	"fmt"
	"os"
)

type Config struct {
	Database  DatabaseConfig
	JWTSecret string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

func Load() (Config, error) {
	cfg := Config{
		Database: DatabaseConfig{
			Host:     os.Getenv("DB_HOST"),
			Port:     os.Getenv("DB_PORT"),
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			Name:     os.Getenv("DB_NAME"),
		},
		JWTSecret: os.Getenv("JWT_SECRET"),
	}

	if err := cfg.Database.validate(); err != nil {
		return Config{}, err
	}

	if cfg.JWTSecret == "" {
		return Config{}, fmt.Errorf(
			"environment variable JWT_SECRET is required",
		)
	}

	return cfg, nil
}

func (d DatabaseConfig) validate() error {
	required := []struct {
		name  string
		value string
	}{
		{"DB_HOST", d.Host},
		{"DB_PORT", d.Port},
		{"DB_USER", d.User},
		{"DB_PASSWORD", d.Password},
		{"DB_NAME", d.Name},
	}

	for _, variable := range required {
		if variable.value == "" {
			return fmt.Errorf(
				"environment variable %s is required",
				variable.name,
			)
		}
	}

	return nil
}
