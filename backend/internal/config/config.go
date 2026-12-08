package config

import (
	"fmt"
	"os"
)

func New() (Config, error) {
	// App config
	appCfg, err := loadApp()
	if err != nil {
		return Config{}, err
	}

	// DB url
	dbUrl, err := loadDb()
	if err != nil {
		return Config{}, err
	}

	// Cache url
	cacheUrl, err := loadCache()
	if err != nil {
		return Config{}, err
	}

	return Config{
		App:      appCfg,
		DbUrl:    dbUrl,
		CacheUrl: cacheUrl,
	}, nil
}

func loadApp() (App, error) {
	name := os.Getenv("APP_NAME")
	if name == "" {
		return App{}, fmt.Errorf("APP_NAME is mandatory")
	}

	env := os.Getenv("APP_ENV")
	if env == "" {
		return App{}, fmt.Errorf("APP_ENV is missing")
	}
	if env != "development" && env != "production" {
		return App{}, fmt.Errorf("APP_ENV must by 'development' or 'production'")
	}

	return App{
		Name: name,
		Env:  Environment(env),
		Port: 8080,
	}, nil
}

func loadDb() (string, error) {
	dbUrl := os.Getenv("POSTGRES_URL")
	if dbUrl == "" {
		return "", fmt.Errorf("Missing database URL")
	}
	return dbUrl, nil
}

func loadCache() (string, error) {
	dbUrl := os.Getenv("REDIS_URL")
	if dbUrl == "" {
		return "", fmt.Errorf("Missing cahce URL")
	}
	return dbUrl, nil
}
