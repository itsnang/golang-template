package db

import (
	"fmt"
	"go-api/src/pkg/logger"
	"net/url"
	"os"

	"go-api/src/modules/user"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type App struct {
	DB *gorm.DB
}

func InitializedConnection() (*gorm.DB, error) {
	username := os.Getenv("DB_USER")
	rawPassword := os.Getenv("DB_PASSWORD")
	password, _ := url.QueryUnescape(rawPassword)
	host := os.Getenv("DB_HOST")
	port := 3306
	dbname := os.Getenv("DB_NAME")
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		username, password, host, port, dbname)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Error("Database initialization failed:", err)
		return nil, err
	}

	logger.Info("Database initialized")
	// AutoMigrate your models
	db.AutoMigrate(&user.UserModel{})

	return db, nil
}

func RegisterConnection(db *gorm.DB) (*App, error) {
	return &App{DB: db}, nil
}
