package config

import "os"

type Config struct {
	Port string
	MongoURI string
	Database string
}

func Load() *Config {
	return &Config{
		Port: getEnv("PORT", "8080"),
		MongoURI: getEnv("MONGO_URI", "mongodb://admin:admin123@localhost:27017"),
		Database: getEnv("MONGO_DB", "myapp"),
	}
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
