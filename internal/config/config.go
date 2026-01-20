package config

import (
	"log"
	"os"
	"strings"
)

type Config struct {
    ServerPort    string
    ServerHost    string
    LogFilePath   string
    LogLevel      string
    LogFormat     string
    Environment   string
    AppName       string
	DbUser string
	DbPass string
	DbHost string
	DbURL string
	DbPort string
	DbName string
	DbMigrationsPath string
}

func Load() *Config {
	dir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
    return &Config{
        ServerPort:       getEnv("SERVER_PORT", "8080"),
        ServerHost:       getEnv("SERVER_HOST", "0.0.0.0"),
		DbUser:           getEnv("DB_USER", "admin"),
		DbPass:           getEnv("DB_PASSWORD", "admin"),
		DbHost:           getEnv("DB_HOST", "localhost"),
		DbPort:           getEnv("DB_PORT", "8089"),
		DbName:           getEnv("DB_NAME", "go-gin-test"),
        LogFilePath:      getEnv("LOG_FILE", "logs/app.log"),
        LogLevel:         getEnv("LOG_LEVEL", "info"),
        LogFormat:        getEnv("LOG_FORMAT", "json"),
        Environment:      getEnv("ENVIRONMENT", "development"),
        AppName:          getEnv("APP_NAME", "myapp"),
        DbMigrationsPath: getEnv("MIGRATIONS_PATH", dir+"/migrations"),
    }
}

func (c *Config) DatabaseURL() string {
    return strings.Join([]string{
        "postgres://",
       	c.DbUser, ":", c.DbPass,
        "@", c.DbHost, ":", c.DbPort,
        "/", c.DbName,
        "?sslmode=disable",
    }, "")
}
func (c *Config) ParentDbUrl() string {
    return strings.Join([]string{
        "postgres://",
       	c.DbUser, ":", c.DbPass,
        "@", c.DbHost, ":", c.DbPort,
        "/postgres?sslmode=disable",
    }, "")
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}