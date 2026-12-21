package config

import (
	"belajar-golang/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	dsn := "root:@tcp(127.0.0.1:3307)/db_belajar_golang?charset=utf8mb4&parseTime=True&loc=Local"
	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Gagal koneksi ke database MySQL: " + err.Error())
	}

	database.AutoMigrate(&models.Produk{}, &models.User{})
	DB = database
}
