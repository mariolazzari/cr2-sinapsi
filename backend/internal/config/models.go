package config

type Environment string

const (
	EnvDev  Environment = "development"
	EnvProd Environment = "production"
)

type App struct {
	Name string
	Env  Environment
	Port int
}

type Config struct {
	App      App
	DbUrl    string
	CacheUrl string
}
