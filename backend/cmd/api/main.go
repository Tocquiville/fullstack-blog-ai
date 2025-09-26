package main

import (
	"fmt"
	"log"
	"net/http"

	"fullstack-blog/backend/internal/config"
	"fullstack-blog/backend/internal/database"
	"fullstack-blog/backend/internal/router"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Could not load config: %v", err)
	}

	// 初始化数据库
	db, err := database.Initialize(cfg.DSN)
	if err != nil {
		log.Fatalf("Could not initialize database: %v", err)
	}

	// 设置路由
	r := router.Setup(db)

	// 启动服务器
	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("Starting server on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Could not start server: %v", err)
	}
}
