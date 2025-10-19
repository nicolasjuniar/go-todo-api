package main

import (
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jinzhu/gorm"
)

var DB *gorm.DB // variabel global untuk koneksi database

func ConnectDatabase() {
	var err error
	dsn := "root:admin@tcp(127.0.0.1:3306)/todo_db?charset=utf8mb4&parseTime=True&loc=Local"

	DB, err = gorm.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Gagal konek ke database:", err)
	}

	fmt.Println("✅ Database connected!")
}
