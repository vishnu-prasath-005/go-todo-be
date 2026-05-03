package config

type AuthConfig struct {
	JwtSecret string `env:"JwtSecret,required"`
}
