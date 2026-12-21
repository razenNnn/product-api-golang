package main

import (
	"belajar-golang/config"
	"belajar-golang/controllers"
	"belajar-golang/middlewares"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDatabase()

	r := gin.Default()

	// Rute Publik (tanpa login)
	r.POST("/register", controllers.Register)
	r.POST("/login", controllers.Login)
	r.GET("/produk", controllers.GetProduk)

	// Rute Terproteksi (wajib Bearer Token JWT)
	protected := r.Group("")
	protected.Use(middlewares.AuthMiddleware())
	{
		protected.POST("/produk", controllers.CreateProduk)
		protected.POST("/produk/bulk", controllers.CreateBulkProduk)
		protected.PUT("/produk/:id", controllers.UpdateProduk)
		protected.DELETE("/produk/:id", controllers.DeleteProduk)
	}

	r.Run(":8080")
}