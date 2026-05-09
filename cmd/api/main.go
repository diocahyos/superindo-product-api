package main

import (
	"log"
	"superindo-product-api/internal/product/entity"
	"superindo-product-api/internal/product/handler"
	"superindo-product-api/internal/product/repository"
	"superindo-product-api/internal/product/usecase"
	"superindo-product-api/pkg/config"
	"superindo-product-api/pkg/database"
	"superindo-product-api/pkg/logger"
	redispkg "superindo-product-api/pkg/redis"
	"superindo-product-api/seeder"

	"github.com/gin-gonic/gin"

	_ "superindo-product-api/docs"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Superindo Product API
// @version 1.0
// @description REST API for managing supermarket products.
// @host localhost:8080
// @BasePath /
func main() {
	cfg := config.Load()
	// Initialize logger
	slogger := logger.NewLogger("superindo-api", false)

	// Connect to database
	db, err := database.NewPostgresConnection(database.Config{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		DBName:   cfg.DBName,
	}, slogger)
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}

	// Auto migrate
	if err := db.AutoMigrate(&entity.Product{}); err != nil {
		log.Fatal("failed to migrate database:", err)
	}

	// Seed data
	if err := seeder.SeedProducts(db, slogger); err != nil {
		log.Fatal("failed to seed data:", err)
	}

	// Connect to Redis
	redisClient, err := redispkg.NewRedisClient(redispkg.Config{
		Host: cfg.RedisHost,
		Port: cfg.RedisPort,
	}, slogger)
	if err != nil {
		log.Fatal("failed to connect redis:", err)
	}

	// Initialize layers
	productRepo := repository.NewProductRepository(db)
	productCache := repository.NewProductCacheRepository(productRepo, redisClient, slogger)
	productUsecase := usecase.NewProductUsecase(productCache)
	producthandler := handler.NewProductHandler(productUsecase, slogger)

	// Setup router
	router := gin.Default()

	// Product routes
	product := router.Group("/products")
	{
		product.POST("", producthandler.Create)
		product.GET("", producthandler.FindAll)
		product.GET("/:id", producthandler.FindByID)
		product.PUT("/:id", producthandler.Update)
		product.DELETE("/:id", producthandler.Delete)
	}

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Start server
	slogger.Info("server strarting on :" + cfg.AppPort)
	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatal("failed to start server:", err)
	}
}
