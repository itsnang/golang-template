package main

import (
	app "go-api/src/app"
	"go-api/src/pkg/logger"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load() // loads .env from current directory
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	logger.Init(false)

	// Initialize database (if needed)
	appDB, err := app.InitializedDB()
	if err != nil {
		logger.Error("Database initialization failed:", err)
		log.Fatal(err)
	}
	// Extract *gorm.DB from *db.App (assuming appDB.DB is *gorm.DB)
	appInstance, err := app.InitializedApp(appDB.DB)
	if err != nil {
		logger.Error("App initialization failed:", err)
		//log.Fatalf("App initialization failed: %v", err)
	}

	logger.Info("Server running on http://localhost:8080")
	logger.Fatal(http.ListenAndServe(":8080", appInstance.Router))
}
