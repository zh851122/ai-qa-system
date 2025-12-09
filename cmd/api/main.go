package main

import (
	"ai-qa-system/internal/api"
	"ai-qa-system/internal/config"
	"ai-qa-system/internal/repository"
	"ai-qa-system/internal/service"
	"ai-qa-system/internal/utils"
	"ai-qa-system/pkg/ai"
	"ai-qa-system/pkg/vector"
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	if err := config.LoadConfig("configs/config.yaml"); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	cfg := config.GetConfig()

	// 初始化数据库
	dbCfg := utils.DatabaseConfig{
		Host:            cfg.Database.MySQL.Host,
		Port:            cfg.Database.MySQL.Port,
		User:            cfg.Database.MySQL.User,
		Password:        cfg.Database.MySQL.Password,
		DBName:          cfg.Database.MySQL.DBName,
		MaxIdleConns:    cfg.Database.MySQL.MaxIdleConns,
		MaxOpenConns:    cfg.Database.MySQL.MaxOpenConns,
		ConnMaxLifetime: time.Duration(cfg.Database.MySQL.ConnMaxLifetime),
	}

	if err := utils.InitMySQL(dbCfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer utils.CloseDB()

	// 初始化向量数据库
	vectorStore, err := vector.NewStore(
		cfg.VectorDB.Milvus.Host,
		cfg.VectorDB.Milvus.Port,
		cfg.VectorDB.Milvus.CollectionName,
	)
	if err != nil {
		log.Fatalf("Failed to initialize vector store: %v", err)
	}
	defer vectorStore.Close()

	// 初始化AI客户端
	aiClient := ai.NewClient(cfg.AI.OpenAI.APIKey)

	// 初始化仓库和服务
	docRepo := repository.NewDocumentRepository()
	qaRepo := repository.NewQARepository()
	qaService := service.NewQAService(docRepo, qaRepo, aiClient, vectorStore)

	// 初始化HTTP处理器
	handler := api.NewHandler(qaService)

	// 设置Gin模式
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建路由
	router := gin.Default()

	// 添加中间件
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// 注册路由
	v1 := router.Group("/api/v1")
	{
		v1.POST("/qa", handler.AskQuestion)
		v1.POST("/documents", handler.UploadDocument)
		v1.GET("/documents", handler.GetDocuments)
	}

	// 健康检查
	router.GET("/health", handler.HealthCheck)
	router.GET("/metrics", func(c *gin.Context) {
		// Prometheus metrics endpoint
		c.JSON(200, gin.H{"status": "metrics endpoint"})
	})

	// 启动服务器
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}