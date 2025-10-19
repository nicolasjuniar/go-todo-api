package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	ConnectDatabase() // panggil fungsi koneksi ke database

	router := gin.Default() // inisialisasi router dari Gin

	// route test
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Server berjalan dengan baik 🚀",
		})
	})

	router.Run(":8080") // jalankan server di port 8080
}
