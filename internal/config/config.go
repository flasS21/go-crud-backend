package config

type Config struct {
	App AppConfig
	DB  DBConfig
}

type AppConfig struct {
	Port string
	Env  string
}

type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

func Load() (*Config, error) {
	dbPort, err := getEnvInt("DB_PORT")
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		App: AppConfig{
			Port: getEnv("APP_PORT"),
			Env:  getEnv("APP_ENV"),
		},
		DB: DBConfig{
			Host:     getEnv("DB_HOST"),
			Port:     dbPort,
			User:     getEnv("DB_USER"),
			Password: getEnv("DB_PASSWORD"),
			Name:     getEnv("DB_NAME"),
			SSLMode:  getEnv("DB_SSLMODE"),
		},
	}

	return cfg, nil
}
