package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	Database  DatabaseConfig  `mapstructure:"database"`
	Auth      AuthConfig      `mapstructure:"auth"`
	Proxy     ProxyConfig     `mapstructure:"proxy"`
	Metrics   MetricsConfig   `mapstructure:"metrics"`
	RateLimit RateLimitConfig `mapstructure:"rateLimit"`
}

type ServerConfig struct {
	Port            int           `mapstructure:"port"`
	ReadTimeout     time.Duration `mapstructure:"readTimeout"`
	WriteTimeout    time.Duration `mapstructure:"writeTimeout"`
	CORSAllowOrigin string        `mapstructure:"corsAllowOrigin"`
}

type DatabaseConfig struct {
	Driver   string `mapstructure:"driver"`
	DSN      string `mapstructure:"dsn"`
	MaxConns int    `mapstructure:"maxConns"`
}

type AuthConfig struct {
	JWTSecret            string        `mapstructure:"jwtSecret"`
	JWTExpiration        time.Duration `mapstructure:"jwtExpiration"`
	BcryptCost           int           `mapstructure:"bcryptCost"`
	EncryptionKey        string        `mapstructure:"encryptionKey"`
	APIKeyPrefix         string        `mapstructure:"apiKeyPrefix"`
	DefaultAPIKeyExpiry  time.Duration `mapstructure:"defaultApiKeyExpiry"`
}

type ProxyConfig struct {
	DefaultTimeout     time.Duration `mapstructure:"defaultTimeout"`
	MaxRetries         int           `mapstructure:"maxRetries"`
	EnableRateLimit    bool          `mapstructure:"enableRateLimit"`
	MaxBodySize        int64         `mapstructure:"maxBodySize"`
}

type MetricsConfig struct {
	WSPushInterval time.Duration `mapstructure:"wsPushInterval"`
	WindowSize     int           `mapstructure:"windowSize"`
}

type RateLimitConfig struct {
	Enabled            bool `mapstructure:"enabled"`
	RequestsPerMinute  int  `mapstructure:"requestsPerMinute"`
	BurstSize          int  `mapstructure:"burstSize"`
}

func Load() (*Config, error) {
	v := viper.New()

	// Default values
	v.SetDefault("server.port", 8080)
	v.SetDefault("server.readTimeout", "30s")
	v.SetDefault("server.writeTimeout", "30s")
	v.SetDefault("server.corsAllowOrigin", "*")

	v.SetDefault("database.driver", "sqlite")
	v.SetDefault("database.dsn", "./data/gateway.db")
	v.SetDefault("database.maxConns", 25)

	v.SetDefault("auth.jwtSecret", "")
	v.SetDefault("auth.jwtExpiration", "24h")
	v.SetDefault("auth.bcryptCost", 12)
	v.SetDefault("auth.encryptionKey", "")
	v.SetDefault("auth.apiKeyPrefix", "sk-agh")
	v.SetDefault("auth.defaultApiKeyExpiry", "8760h") // 1 year

	v.SetDefault("proxy.defaultTimeout", "120s")
	v.SetDefault("proxy.maxRetries", 2)
	v.SetDefault("proxy.enableRateLimit", false)
	v.SetDefault("proxy.maxBodySize", 10485760) // 10MB

	v.SetDefault("metrics.wsPushInterval", "1s")
	v.SetDefault("metrics.windowSize", 60)

	v.SetDefault("rateLimit.enabled", false)
	v.SetDefault("rateLimit.requestsPerMinute", 100)
	v.SetDefault("rateLimit.burstSize", 20)

	// Config file (optional)
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("./configs")
	v.AddConfigPath(".")
	_ = v.ReadInConfig()

	// Environment variable overrides
	v.SetEnvPrefix("AGH")
	v.AutomaticEnv()

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	if cfg.Auth.JWTSecret == "" || cfg.Auth.EncryptionKey == "" {
		return nil, fmt.Errorf("AGH_JWT_SECRET and AGH_ENCRYPTION_KEY environment variables are required")
	}

	return &cfg, nil
}
