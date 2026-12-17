package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)


type Config struct {
	Server ServerConfig
	Database DatabaseConfig
	JWT JWTConfig
	AWS AWSConfig
	Upload UploadConfig
}
type ServerConfig struct {
	Port string
	GINMode string
}

type DatabaseConfig struct {
	Host string
	Port string
	User string
	Password string
	SSLMode string
	Name string
}

type JWTConfig struct {
	Secret string
	ExpiresIn time.Duration
	RefreshTokenExpiresIn time.Duration
}

type AWSConfig struct {
	Region string
	AccessKeyID string
	SecretAccessKey string
	S3Bucket string
	S3Endpoint string
}

type UploadConfig struct {
	Path string
	MaxFileSize int64
}


func Load() (*Config, error) {
	_ = godotenv.Load()

	jwtExpiration, _ := time.ParseDuration(getEnv("JWT_EXPIRES_IN", "24h"))
	refreshTokenExpires, _ := time.ParseDuration(getEnv("REFRESH_TOKEN_EXPIRES_IN", "72h"))
	maxUploadSize, _ := strconv.ParseInt(getEnv("MAX_UPLOAD_SIZE", "104857600"), 10, 64)

	return &Config{
		Server: ServerConfig{
			Port: getEnv("PORT", "8080"),
			GINMode: getEnv("GIN_MODE", "debug"),
		},
		Database: DatabaseConfig{
			Host: getEnv("DB_HOST", "localhost"),
			Port: getEnv("DB_PORT", "5432"),
			User: getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", ""),
			SSLMode: getEnv("DB_SSL_MODE", "disable"),
			Name: getEnv("DB_NAME", ""),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", "secret"),
			ExpiresIn: jwtExpiration,
			RefreshTokenExpiresIn: refreshTokenExpires,
		},
		AWS: AWSConfig{
			Region: getEnv("AWS_REGION", "us-east-1"),
			AccessKeyID: getEnv("AWS_ACCESS_KEY_ID", ""),
			SecretAccessKey: getEnv("AWS_SECRET_ACCESS_KEY", ""),
			S3Bucket: getEnv("AWS_S3_BUCKET", ""),
			S3Endpoint: getEnv("AWS_S3_ENDPOINT", ""),
		},
		Upload: UploadConfig{
			Path: getEnv("UPLOAD_PATH", "uploads"),
			MaxFileSize: maxUploadSize,
		},
	}, nil
}


func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

