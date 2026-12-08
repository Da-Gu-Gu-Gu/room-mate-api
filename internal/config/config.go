package config

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type SERVERConfig struct {
	Port string
	Env  string
}

type Config struct {
	DatabaseURL    string
	JWTSecret      string
	ServerConfig   SERVERConfig
	GoogleClientId string
	AppleClientId  string
	AWSRegion      string
	AWSS3Bucket    string
}

// LoadDatabaseURL is shared by the server and migration runner.
func LoadDatabaseURL() (string, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", errors.New("could not read .env")
	}
	if raw := os.Getenv("DATABASE_URL"); raw != "" {
		u, err := url.Parse(raw)
		if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" || strings.Trim(u.Path, "/") == "" {
			return "", errors.New("invalid DATABASE_URL")
		}
		return raw, nil
	}
	if env := os.Getenv("SERVER_ENV"); env == "stag" || env == "prod" {
		return "", errors.New("DATABASE_URL is required in stag and prod")
	}
	name, user, port := os.Getenv("DATABASE_NAME"), os.Getenv("DATABASE_USER"), os.Getenv("DATABASE_PORT")
	if name == "" || user == "" || port == "" {
		return "", errors.New("configure DATABASE_URL or local DATABASE_NAME, DATABASE_USER and DATABASE_PORT")
	}
	u := url.URL{Scheme: "postgresql", Host: net.JoinHostPort("localhost", port), Path: "/" + name, User: url.UserPassword(user, os.Getenv("DATABASE_PASSWORD")), RawQuery: "sslmode=disable"}
	return u.String(), nil
}

func LoadEnv() (*Config, error) {
	dsn, err := LoadDatabaseURL()
	if err != nil {
		return nil, err
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = os.Getenv("SERVER_PORT")
	}
	if port == "" {
		port = "8080"
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return nil, errors.New("invalid server port")
	}
	if strings.TrimSpace(os.Getenv("JWT_SECRET")) == "" {
		return nil, errors.New("JWT_SECRET is required")
	}
	if strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID")) == "" {
		return nil, errors.New("GOOGLE_CLIENT_ID is required")
	}
	return &Config{
		DatabaseURL: dsn,
		ServerConfig: SERVERConfig{
			Port: port,
			Env:  os.Getenv("SERVER_ENV"),
		},
		JWTSecret:      os.Getenv("JWT_SECRET"),
		GoogleClientId: os.Getenv("GOOGLE_CLIENT_ID"),
		AppleClientId:  os.Getenv("APPLE_CLIENT_ID"),
		AWSRegion:      os.Getenv("AWS_REGION"),
		AWSS3Bucket:    os.Getenv("AWS_S3_BUCKET"),
	}, nil
}
