package main

import (
	"go-gorm-clean-api/config"
	"go-gorm-clean-api/internal/database"
	"go-gorm-clean-api/internal/domain"
	"go-gorm-clean-api/internal/handler"
	"go-gorm-clean-api/internal/repository"
	"go-gorm-clean-api/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.MustLoadConfig()
	db := database.ConnectDB(cfg)
	db.AutoMigrate(&domain.Video{})
	videoRepo := repository.NewVideoRepository(db)
	videoService := service.NewVideoService(videoRepo)
	videoHandler := handler.NewVideoHandler(videoService)
	r := gin.Default()
	api := r.Group("/api/v1")
	{
		api.POST("/videos", videoHandler.CreateVideo)
		api.GET("/videos", videoHandler.GetVideo)
	}

	r.Run(":" + cfg.HTTPServer.Address + ":" + cfg.Database.Port)

}
