package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	App      App
	Server   ServerConfig
	DB       DBConfig
	JWT      JWTConfig
	Redis    RedisConfig
	Telegram TelegramConfig
	Storage  StorageConfig
	CORS     CORSConfig
}

type App struct {
	Env      string     `env:"APP_ENV" envDefault:"local"`
	LogLevel slog.Level `env:"LOG_LEVEL" envDefault:"info"`
	LogFile  string     `env:"LOG_FILE" envDefault:"app.log"`
}

type ServerConfig struct {
	Port            string        `env:"SERVER_PORT" envDefault:":8080"`
	ReadTimeout     time.Duration `env:"SERVER_READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout    time.Duration `env:"SERVER_WRITE_TIMEOUT" envDefault:"10s"`
	ShutdownTimeout time.Duration `env:"SERVER_SHUTDOWN_TIMEOUT" envDefault:"10s"`
}

type DBConfig struct {
	Host     string `env:"DB_HOST,required"`
	Port     string `env:"DB_PORT" envDefault:"5432"`
	User     string `env:"DB_USER,required"`
	Password string `env:"DB_PASSWORD,required"`
	Name     string `env:"DB_NAME,required"`
	SSLMode  string `env:"DB_SSLMODE" envDefault:"disable"`
}

type JWTConfig struct {
	Secret     string        `env:"JWT_SECRET,required"`
	AccessTTL  time.Duration `env:"JWT_ACCESS_TTL" envDefault:"15m"`
	RefreshTTL time.Duration `env:"JWT_REFRESH_TTL" envDefault:"720h"`
}

type RedisConfig struct {
	Host     string `env:"REDIS_HOST" envDefault:"localhost"`
	Port     string `env:"REDIS_PORT" envDefault:"6379"`
	Password string `env:"REDIS_PASSWORD"`
	DB       int    `env:"REDIS_DB" envDefault:"0"`
}

type TelegramConfig struct {
	BotToken string `env:"TELEGRAM_BOT_TOKEN" envDefault:""`
	ChatID   int64  `env:"TELEGRAM_CHAT_ID" envDefault:"0"`
}

type StorageConfig struct {
	LocalDir string `env:"STORAGE_LOCAL_DIR" envDefault:"./uploads"`
}

type CORSConfig struct {
	AllowedOrigins []string `env:"CORS_ALLOWED_ORIGINS" envDefault:"http://localhost:5173"`
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	var cfg Config
	opts := env.Options{RequiredIfNoDef: true}
	if err := env.ParseWithOptions(&cfg, opts); err != nil {
		return nil, err
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return &cfg, nil
}

func (c *Config) validate() error {
	var errs []error

	if len(c.JWT.Secret) < 32 {
		errs = append(errs, errors.New("JWT_SECRET must be at least 32 characters"))
	}

	if c.JWT.AccessTTL <= 0 || c.JWT.RefreshTTL <= 0 {
		errs = append(errs, fmt.Errorf("JWT_ACCESS_TTL (%s) and JWT_REFRESH_TTL (%s) must be greater than 0",
			c.JWT.AccessTTL, c.JWT.RefreshTTL))
	}

	if c.JWT.AccessTTL >= c.JWT.RefreshTTL {
		errs = append(errs, fmt.Errorf("JWT_ACCESS_TTL (%s) must be less than JWT_REFRESH_TTL (%s)",
			c.JWT.AccessTTL, c.JWT.RefreshTTL))
	}

	allowedEnvs := []string{"local", "dev", "prod"}
	if !slices.Contains(allowedEnvs, c.App.Env) {
		errs = append(errs, fmt.Errorf(
			"invalid App.Env %q: must be one of %v",
			c.App.Env,
			allowedEnvs,
		))
	}

	hasValidOrigin := false
	for _, origin := range c.CORS.AllowedOrigins {
		if strings.TrimSpace(origin) != "" {
			hasValidOrigin = true
			break
		}
	}

	if !hasValidOrigin {
		errs = append(errs, errors.New("CORS.AllowedOrigins must contain at least one non-empty origin"))
	}

	return errors.Join(errs...)
}
