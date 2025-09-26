package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config 存储所有应用程序的配置
type Config struct {
	DSN  string
	Port int
}

// Load 从 .env 文件加载配置
func Load() (*Config, error) {
	// 在开发环境中，从 .env 文件加载
	if os.Getenv("APP_ENV") != "production" {
		err := godotenv.Load()
		if err != nil {
			// .env 文件不是必需的，所以只记录警告
			// log.Printf("Warning: could not load .env file: %v", err)
		}
	}

	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = "host=localhost user=blog_user password=your_password dbname=blog_db port=5432 sslmode=disable"
	}

	portStr := os.Getenv("PORT")
	if portStr == "" {
		portStr = "8080"
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, err
	}

	return &Config{
		DSN:  dsn,
		Port: port,
	}, nil
}
