package database

import (
	"fullstack-blog/backend/internal/models"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Initialize 初始化数据库连接并运行迁移
func Initialize(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	log.Println("Database connection successful.")

	// 自动迁移
	err = db.AutoMigrate(&models.Post{})
	if err != nil {
		return nil, err
	}
	log.Println("Database migration successful.")

	return db, nil
}
