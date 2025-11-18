package app

var Config struct {
	Server struct {
		Port string `env:"PORT" envDefault:"8081"`
	} `envPrefix:"SERVER_"`
}
