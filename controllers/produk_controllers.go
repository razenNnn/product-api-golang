package controllers

import (
	"belajar-golang/config"
	"belajar-golang/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GET /produk
func GetProduk(c *gin.Context) {
	var daftarProduk []models.Produk
	config.DB.Find(&daftarProduk)

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   daftarProduk,
	})
}

// POST /produk
func CreateProduk(c *gin.Context) {
	var produkBaru models.Produk
	if err := c.ShouldBindJSON(&produkBaru); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Create(&produkBaru)
	c.JSON(http.StatusCreated, gin.H{
		"message": "Produk berhasil disimpan ke database!",
		"data":    produkBaru,
	})
}

// PUT /produk/:id
func UpdateProduk(c *gin.Context) {
	id := c.Param("id")
	var produk models.Produk

	if err := config.DB.First(&produk, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Produk tidak ditemukan"})
		return
	}

	var input models.Produk
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	produk.Nama = input.Nama
	produk.Harga = input.Harga
	config.DB.Save(&produk)

	c.JSON(http.StatusOK, gin.H{
		"message": "Produk berhasil diupdate!",
		"data":    produk,
	})
}

// DELETE /produk/:id
func DeleteProduk(c *gin.Context) {
	id := c.Param("id")
	var produk models.Produk

	if err := config.DB.First(&produk, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Produk tidak ditemukan"})
		return
	}

	config.DB.Delete(&produk)
	c.JSON(http.StatusOK, gin.H{
		"message": "Produk berhasil dihapus dari database!",
	})
}

// POST /produk/bulk
func CreateBulkProduk(c *gin.Context) {
	var daftarProduk []models.Produk
	if err := c.ShouldBindJSON(&daftarProduk); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := config.DB.Create(&daftarProduk).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan daftar menu"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Semua menu berhasil ditambahkan ke database!",
		"total":   len(daftarProduk),
		"data":    daftarProduk,
	})
}