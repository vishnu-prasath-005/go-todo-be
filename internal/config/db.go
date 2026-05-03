package config

type DbConfig struct {
	DbName     string `env:"DbName,required"`
	DbPort     int    `env:"DbPort,required" envDefault:"5432"`
	DbHost     string `env:"DbHost,required"`
	DbPassword string `env:"DbPassword,required"`
	DbUser     string `env:"DbUser,required"`
}
