package config

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig
	DB       DBConfig
	Redis    RedisConfig
	Telegram TelegramConfig
	MiniApp  MiniAppConfig
}

type AppConfig struct {
	Env  string
	Port string
	Log  string
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
}

type TelegramConfig struct {
	Token    string
	Username string
}

type MiniAppConfig struct {
	URL string
}

func MustLoad() *Config {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv() // Читаем переменные окружения

	// Пытаемся прочитать .env, но если его нет — не падаем
	if err := viper.ReadInConfig(); err != nil {
		// Если это ошибка "файл не найден" — это нормально для Railway
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			// Только если это другая ошибка — логируем warning
			log.Printf("warning: config file not loaded: %v", err)
		}
		// В любом случае продолжаем работу (будем читать из ENV)
	}

	cfg := &Config{
		App: AppConfig{
			Env:  getEnvWithDefault("APP_ENV", viper.GetString("APP_ENV")),
			Port: getEnvWithDefault("PORT", viper.GetString("APP_PORT")),
			Log:  getEnvWithDefault("LOG_LEVEL", viper.GetString("LOG_LEVEL")),
		},
		DB:    loadDBConfig(),
		Redis: loadRedisConfig(),
		Telegram: TelegramConfig{
			Token:    getEnvWithDefault("TELEGRAM_BOT_TOKEN", viper.GetString("TELEGRAM_BOT_TOKEN")),
			Username: getEnvWithDefault("TELEGRAM_BOT_USERNAME", viper.GetString("TELEGRAM_BOT_USERNAME")),
		},
		MiniApp: MiniAppConfig{
			URL: getEnvWithDefault("MINI_APP_URL", viper.GetString("MINI_APP_URL")),
		},
	}

	if cfg.Telegram.Token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN is required")
	}

	return cfg
}

func (c *DBConfig) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.User, c.Password, c.Host, c.Port, c.Name, c.SSLMode)
}

func (c *RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}

// getEnvWithDefault возвращает значение из ENV, если оно задано, иначе default
func getEnvWithDefault(envKey, defaultValue string) string {
	if v := os.Getenv(envKey); v != "" {
		return v
	}
	return defaultValue
}

// loadDBConfig загружает конфиг БД. Поддерживает как отдельные переменные,
// так и единый DATABASE_URL (используется на Railway, Heroku и т.д.)
func loadDBConfig() DBConfig {
	// Если задан DATABASE_URL — парсим его
	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		return parseDatabaseURL(dbURL)
	}
	// Иначе читаем отдельные переменные
	return DBConfig{
		Host:     viper.GetString("DB_HOST"),
		Port:     viper.GetString("DB_PORT"),
		User:     viper.GetString("DB_USER"),
		Password: viper.GetString("DB_PASSWORD"),
		Name:     viper.GetString("DB_NAME"),
		SSLMode:  getEnvWithDefault("DB_SSLMODE", "require"), // На Railway нужен require
	}
}

// parseDatabaseURL парсит URL вида postgres://user:pass@host:port/dbname
func parseDatabaseURL(dbURL string) DBConfig {
	// Упрощенный парсер для формата postgres://user:password@host:port/dbname
	u, err := url.Parse(dbURL)
	if err != nil {
		panic(fmt.Sprintf("invalid DATABASE_URL: %v", err))
	}
	password, _ := u.User.Password()
	port := u.Port()
	if port == "" {
		port = "5432"
	}
	dbName := strings.TrimPrefix(u.Path, "/")
	sslmode := u.Query().Get("sslmode")
	if sslmode == "" {
		sslmode = "require"
	}
	return DBConfig{
		Host:     u.Hostname(),
		Port:     port,
		User:     u.User.Username(),
		Password: password,
		Name:     dbName,
		SSLMode:  sslmode,
	}
}

// loadRedisConfig загружает конфиг Redis. Поддерживает REDIS_URL.
func loadRedisConfig() RedisConfig {
	if redisURL := os.Getenv("REDIS_URL"); redisURL != "" {
		return parseRedisURL(redisURL)
	}
	return RedisConfig{
		Host:     viper.GetString("REDIS_HOST"),
		Port:     viper.GetString("REDIS_PORT"),
		Password: viper.GetString("REDIS_PASSWORD"),
	}
}

// parseRedisURL парсит URL вида redis://[:password@]host:port
func parseRedisURL(redisURL string) RedisConfig {
	u, err := url.Parse(redisURL)
	if err != nil {
		panic(fmt.Sprintf("invalid REDIS_URL: %v", err))
	}
	password, _ := u.User.Password()
	port := u.Port()
	if port == "" {
		port = "6379"
	}
	return RedisConfig{
		Host:     u.Hostname(),
		Port:     port,
		Password: password,
	}
}
