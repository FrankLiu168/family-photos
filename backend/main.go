package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/ted/family-photos/internal/config"
	"github.com/ted/family-photos/internal/database"
	"github.com/ted/family-photos/internal/handler"
	"github.com/ted/family-photos/internal/middleware"
	"github.com/ted/family-photos/internal/repository"
	"github.com/ted/family-photos/internal/service"
	"github.com/ted/family-photos/internal/storage"
)

func main() {
	cfg := config.Load()

	db := database.Connect(cfg.DatabaseDSN)

	absUploadDir, _ := filepath.Abs(cfg.UploadDir)
	os.MkdirAll(absUploadDir, 0755)
	localStorage := storage.NewLocalStorage(absUploadDir)

	userRepo := repository.NewUserRepo(db)
	familyRepo := repository.NewFamilyRepo(db)
	albumRepo := repository.NewAlbumRepo(db)
	photoRepo := repository.NewPhotoRepo(db)	

	authService := service.NewAuthService(userRepo, familyRepo, cfg.JWTSecret)
	familyService := service.NewFamilyService(familyRepo, userRepo)
	albumService := service.NewAlbumService(albumRepo, photoRepo, familyRepo)
	photoService := service.NewPhotoService(photoRepo, albumRepo, absUploadDir)

	authHandler := handler.NewAuthHandler(authService)
	familyHandler := handler.NewFamilyHandler(familyService, authService)
	albumHandler := handler.NewAlbumHandler(albumService, localStorage)
	photoHandler := handler.NewPhotoHandler(photoService, albumService)


	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	r.Static("/uploads", absUploadDir)

	auth := r.Group("/api/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	r.GET("/api/public/albums", albumHandler.ListPublic)

	r.GET("/api/photos/:id/thumb", photoHandler.Thumbnail)
	r.GET("/api/albums/:id", albumHandler.Get)
	r.GET("/api/albums/:id/photos", photoHandler.List)
	api := r.Group("/api")
	api.Use(middleware.AuthRequired(cfg.JWTSecret))
	{
		api.GET("/auth/me", authHandler.Me)

		api.POST("/family/create", familyHandler.Create)
		api.POST("/family/join-user", familyHandler.JoinWithUser)
		api.GET("/family", familyHandler.GetFamily)
		api.GET("/family/members", familyHandler.Members)
		api.DELETE("/family/members/:id", familyHandler.RemoveMember)
		api.POST("/family/invite-code", familyHandler.RegenerateInviteCode)
		api.POST("/family/leave", familyHandler.Leave)
		api.POST("/family/delete", familyHandler.Delete)

		api.GET("/albums", albumHandler.List)
		api.POST("/albums", albumHandler.Create)	
		api.PUT("/albums/:id", albumHandler.Update)
		api.DELETE("/albums/:id", albumHandler.Delete)

		api.POST("/albums/:id/photos", photoHandler.Upload)		
		api.GET("/albums/:id/zip", photoHandler.ZipDownload)
		api.DELETE("/photos/:id", photoHandler.Delete)
		api.GET("/photos/:id/download", photoHandler.Download)
		api.PUT("/photos/:id/cover", photoHandler.SetCover)

	}

	r.POST("/api/family/join", familyHandler.Join)

	log.Printf("Server starting on port %s", cfg.ServerPort)
	r.Run(":" + cfg.ServerPort)
}