package main

import (
	"os"

	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"threads-service/internal/api/routes"
	"threads-service/internal/models"
	"threads-service/pkg"
)

func main() {
	// Load env
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()
	_ = viper.ReadInConfig()

	// Logger
	logger := pkg.NewLogger()
	defer logger.Sync()

	// DB
	db, err := gorm.Open(postgres.Open(viper.GetString("DATABASE_URL")), &gorm.Config{})
	if err != nil {
		logger.Fatal("failed to connect database", zap.Error(err))
	}

	// Migrate
	if err := db.AutoMigrate(&models.Thread{}, &models.Comment{}); err != nil {
		logger.Fatal("failed to migrate", zap.Error(err))
	}

	// Start server
	r := routes.SetupRouter(db, logger)
	port := viper.GetString("PORT")
	if port == "" {
		port = "8080"
	}
	logger.Info("server started", zap.String("port", port))
	if err := r.Run(":" + port); err != nil {
		logger.Fatal("server error", zap.Error(err))
		os.Exit(1)
	}
}
