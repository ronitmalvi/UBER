package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	AppName    string
	ServerPort string

	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	DBSSLMode   string
	JWTSecret   string
	JWTIssuer   string
	JWTAudience string

	// MetricsToken, when set, protects GET /metrics with a bearer token.
	MetricsToken string

	RedisHost     string
	RedisPort     string
	RedisUsername string
	RedisPassword string
	RedisDB       int
	RedisTLS      bool

	MatchRadiusKm     float64
	DispatchInterval  time.Duration
	AssignmentRetry   time.Duration
	AssignmentTimeout time.Duration
}

// Load reads settings from a .env file (path overridable with
// APP_CONFIG_FILE) and from environment variables, which take precedence.
// The file is optional so the service also runs in Docker with env vars only.
func Load() *Config {
	v := viper.New()

	v.SetDefault("APP_NAME", "ride-service")
	v.SetDefault("SERVER_PORT", "8080")
	v.SetDefault("DB_HOST", "localhost")
	v.SetDefault("DB_PORT", "5432")
	v.SetDefault("DB_SSLMODE", "disable")
	v.SetDefault("REDIS_HOST", "localhost")
	v.SetDefault("JWT_ISSUER", "uber-auth")
	v.SetDefault("JWT_AUDIENCE", "uber-api")
	v.SetDefault("REDIS_PORT", "6379")
	v.SetDefault("REDIS_DB", 0)
	v.SetDefault("REDIS_TLS", false)
	v.SetDefault("MATCH_RADIUS_KM", 5.0)
	v.SetDefault("DISPATCH_INTERVAL_SECONDS", 10)
	v.SetDefault("ASSIGNMENT_RETRY_SECONDS", 10)
	v.SetDefault("ASSIGNMENT_TIMEOUT_SECONDS", 300)

	v.AutomaticEnv()

	configPath, explicit := os.LookupEnv("APP_CONFIG_FILE")
	if !explicit {
		configPath = ".env"
	}

	if _, err := os.Stat(configPath); err == nil {
		v.SetConfigFile(configPath)
		v.SetConfigType("env")

		if err := v.ReadInConfig(); err != nil {
			absPath, _ := filepath.Abs(configPath)
			panic(fmt.Sprintf("failed to read config file %q: %v", absPath, err))
		}
	} else if explicit {
		panic(fmt.Sprintf("config file %q set in APP_CONFIG_FILE not found", configPath))
	}

	return &Config{
		AppName:       v.GetString("APP_NAME"),
		ServerPort:    v.GetString("SERVER_PORT"),
		DBHost:        v.GetString("DB_HOST"),
		DBPort:        v.GetString("DB_PORT"),
		DBUser:        v.GetString("DB_USER"),
		DBPassword:    v.GetString("DB_PASSWORD"),
		DBName:        v.GetString("DB_NAME"),
		DBSSLMode:     v.GetString("DB_SSLMODE"),
		JWTSecret:     v.GetString("JWT_SECRET"),
		JWTIssuer:     v.GetString("JWT_ISSUER"),
		JWTAudience:   v.GetString("JWT_AUDIENCE"),
		MetricsToken:  v.GetString("METRICS_TOKEN"),
		RedisHost:     v.GetString("REDIS_HOST"),
		RedisPort:     v.GetString("REDIS_PORT"),
		RedisUsername: v.GetString("REDIS_USERNAME"),
		RedisPassword: v.GetString("REDIS_PASSWORD"),
		RedisDB:       v.GetInt("REDIS_DB"),
		RedisTLS:      v.GetBool("REDIS_TLS"),

		MatchRadiusKm:     v.GetFloat64("MATCH_RADIUS_KM"),
		DispatchInterval:  time.Duration(v.GetInt("DISPATCH_INTERVAL_SECONDS")) * time.Second,
		AssignmentRetry:   time.Duration(v.GetInt("ASSIGNMENT_RETRY_SECONDS")) * time.Second,
		AssignmentTimeout: time.Duration(v.GetInt("ASSIGNMENT_TIMEOUT_SECONDS")) * time.Second,
	}
}
