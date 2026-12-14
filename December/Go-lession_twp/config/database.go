package config

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

func DatabaseDSN() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		_, err := os.Stat(filepath.Join(dir, "go.mod"))
		if err == nil {
			break
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("could not find go.mod from the working directory")
		}
		dir = parent
	}

	if err := godotenv.Load(filepath.Join(dir, ".env")); err != nil {
		return "", err
	}

	dsn := os.Getenv("DB_DSN")

	if dsn == "" {
		return "", errors.New("DB_DSN is empty")
	}

	return dsn, nil
}
