package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config holds all application configuration.
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	S3       S3Config
	JWT      JWTConfig
	App      AppConfig
}

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Host         string
	Port         int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// DatabaseConfig holds PostgreSQL connection settings.
type DatabaseConfig struct {
	Host         string
	Port         int
	User         string
	Password     string
	DBName       string
	SSLMode      string
	MaxOpenConns int
	MaxIdleConns int
	MaxLifetime  time.Duration
}

// DSN returns the PostgreSQL connection string.
func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		d.User, d.Password, d.Host, d.Port, d.DBName, d.SSLMode,
	)
}

// RedisConfig holds Redis connection settings.
type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

// Addr returns the Redis address string.
func (r RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

// S3Config holds S3-compatible storage settings.
type S3Config struct {
	Endpoint        string
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey  string
	UseSSL          bool
	ForcePathStyle  bool
	SignedURLExpiry  time.Duration
}

// JWTConfig holds JWT authentication settings.
type JWTConfig struct {
	AccessSecret      string
	RefreshSecret     string
	AccessExpiration  time.Duration
	RefreshExpiration time.Duration
	Issuer            string
}

// AppConfig holds general application settings.
type AppConfig struct {
	Name          string
	Environment   string
	LogLevel      string
	Version       string
	EncryptionKey string
}

// Load reads configuration from file and environment variables.
func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("/etc/eprocurement")

	// Environment variable overrides
	viper.AutomaticEnv()
	viper.SetEnvPrefix("EP")

	// Set defaults
	setDefaults()

	// Read config file (optional - env vars can override everything)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	cfg := &Config{
		Server: ServerConfig{
			Host:         viper.GetString("server.host"),
			Port:         viper.GetInt("server.port"),
			ReadTimeout:  viper.GetDuration("server.read_timeout"),
			WriteTimeout: viper.GetDuration("server.write_timeout"),
			IdleTimeout:  viper.GetDuration("server.idle_timeout"),
		},
		Database: DatabaseConfig{
			Host:         viper.GetString("database.host"),
			Port:         viper.GetInt("database.port"),
			User:         viper.GetString("database.user"),
			Password:     viper.GetString("database.password"),
			DBName:       viper.GetString("database.dbname"),
			SSLMode:      viper.GetString("database.sslmode"),
			MaxOpenConns: viper.GetInt("database.max_open_conns"),
			MaxIdleConns: viper.GetInt("database.max_idle_conns"),
			MaxLifetime:  viper.GetDuration("database.max_lifetime"),
		},
		Redis: RedisConfig{
			Host:     viper.GetString("redis.host"),
			Port:     viper.GetInt("redis.port"),
			Password: viper.GetString("redis.password"),
			DB:       viper.GetInt("redis.db"),
		},
		S3: S3Config{
			Endpoint:       viper.GetString("s3.endpoint"),
			Region:         viper.GetString("s3.region"),
			Bucket:         viper.GetString("s3.bucket"),
			AccessKeyID:    viper.GetString("s3.access_key_id"),
			SecretAccessKey: viper.GetString("s3.secret_access_key"),
			UseSSL:         viper.GetBool("s3.use_ssl"),
			ForcePathStyle: viper.GetBool("s3.force_path_style"),
			SignedURLExpiry: viper.GetDuration("s3.signed_url_expiry"),
		},
		JWT: JWTConfig{
			AccessSecret:      viper.GetString("jwt.access_secret"),
			RefreshSecret:     viper.GetString("jwt.refresh_secret"),
			AccessExpiration:  viper.GetDuration("jwt.access_expiration"),
			RefreshExpiration: viper.GetDuration("jwt.refresh_expiration"),
			Issuer:            viper.GetString("jwt.issuer"),
		},
		App: AppConfig{
			Name:          viper.GetString("app.name"),
			Environment:   viper.GetString("app.environment"),
			LogLevel:      viper.GetString("app.log_level"),
			Version:       viper.GetString("app.version"),
			EncryptionKey: viper.GetString("app.encryption_key"),
		},
	}

	return cfg, nil
}

func setDefaults() {
	// Server defaults
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.read_timeout", 15*time.Second)
	viper.SetDefault("server.write_timeout", 15*time.Second)
	viper.SetDefault("server.idle_timeout", 60*time.Second)

	// Database defaults
	viper.SetDefault("database.host", "127.0.0.1")
	viper.SetDefault("database.port", 5433)
	viper.SetDefault("database.user", "postgres")
	viper.SetDefault("database.password", "admin")
	viper.SetDefault("database.dbname", "eprocurement")
	viper.SetDefault("database.sslmode", "disable")
	viper.SetDefault("database.max_open_conns", 25)
	viper.SetDefault("database.max_idle_conns", 10)
	viper.SetDefault("database.max_lifetime", 5*time.Minute)

	// Redis defaults
	viper.SetDefault("redis.host", "127.0.0.1")
	viper.SetDefault("redis.port", 6379)
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)

	// S3 defaults
	viper.SetDefault("s3.endpoint", "http://127.0.0.1:9000")
	viper.SetDefault("s3.region", "us-east-1")
	viper.SetDefault("s3.bucket", "eprocurement")
	viper.SetDefault("s3.access_key_id", "minioadmin")
	viper.SetDefault("s3.secret_access_key", "minioadmin")
	viper.SetDefault("s3.use_ssl", false)
	viper.SetDefault("s3.force_path_style", true)
	viper.SetDefault("s3.signed_url_expiry", 15*time.Minute)

	// JWT defaults
	viper.SetDefault("jwt.access_secret", "change-me-access-secret")
	viper.SetDefault("jwt.refresh_secret", "change-me-refresh-secret")
	viper.SetDefault("jwt.access_expiration", 15*time.Minute)
	viper.SetDefault("jwt.refresh_expiration", 7*24*time.Hour)
	viper.SetDefault("jwt.issuer", "eprocurement")

	// App defaults
	viper.SetDefault("app.name", "E-Procurement")
	viper.SetDefault("app.environment", "development")
	viper.SetDefault("app.log_level", "debug")
	viper.SetDefault("app.version", "0.1.0")
	viper.SetDefault("app.encryption_key", "") // Must be set via env var EP_APP_ENCRYPTION_KEY in production
}
