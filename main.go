package main

import (
	"RestfulAPIBarang/config"
	"RestfulAPIBarang/controllers"
	"RestfulAPIBarang/middleware"
	"RestfulAPIBarang/repositories"
	"RestfulAPIBarang/services"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()
	r := gin.Default()

	// Serve static files for uploads
	r.Static("/uploads", "./uploads")

	// Initialize dependencies
	barangRepo := repositories.NewBarangRepository(config.DB)
	barangService := services.NewBarangService(barangRepo)
	barangController := controllers.NewBarangController(barangService)

	authService := services.NewAuthService()
	authController := controllers.NewAuthController(authService)

	uploadService := services.NewUploadService()
	uploadController := controllers.NewUploadController(uploadService, barangService)

	// Public routes
	r.POST("/login", authController.Login)

	// Protected routes
	v1 := r.Group("/barang")
	v1.Use(middleware.AuthMiddleware())
	{
		v1.GET("/", barangController.GetAllBarang)
		v1.POST("/", barangController.CreateBarang)
		v1.PUT("/:id", barangController.UpdateBarang)
		v1.DELETE("/:id", barangController.DeleteBarang)
	}

	// Upload routes (protected)
	upload := r.Group("/barang")
	upload.Use(middleware.AuthMiddleware())
	{
		upload.POST("/:id/gambar", uploadController.UploadGambar)
	}

	r.Run("0.0.0.0:8080")
}
