package main

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/config"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/logger"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/middleware"
	"github.com/smarbltech/smartreg-monolith-go/storage-service/internal/controller"
	"github.com/smarbltech/smartreg-monolith-go/storage-service/internal/service/storage"
)

func main() {
	// init logger and config
	logger.Init("dev")
	smartregProperties, err := config.LoadConfig()
	if err != nil {
		logger.Log.Errorf("could not load smartreg properties: %s", err)
	}
	logger.Log.Info("Config Loaded")

	// create a connection pool to db
	databaseProperties := smartregProperties.Database
	dbConnCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(dbConnCtx, fmt.Sprintf("postgres://%s:%s@%s:%d/%s", databaseProperties.Username, databaseProperties.Password, databaseProperties.Host, databaseProperties.Port, databaseProperties.DbName))
	if err != nil {
		logger.Log.Fatal("cannot connect to db: ", err)
	}
	defer pool.Close()

	// test the connection to db
	if err := pool.Ping(dbConnCtx); err != nil {
		logger.Log.Fatal("cannot connect to db:", err)
	}
	logger.Log.Info("DB Connection Established")

	storageService, err := storage.NewStorageService(smartregProperties)
	if err != nil {
		logger.Log.Fatalf("cannot initialize storage service: %s", err)
	}

	// initialize gin and api router
	// add skip paths to disable auth check for certain APIs
	engine := gin.Default()
	skipPaths := []string{"/auth"}
	apiRouter := engine.Group("/api/v1", middleware.AuthMiddleware(smartregProperties.Security.Jwt.SecretKey, skipPaths...))

	controller.NewStorageController(&controller.StorageControllerDeps{
		ApiRouter:          apiRouter,
		SmartregProperties: smartregProperties,
		StorageService:     storageService,
	})

	engine.Run(fmt.Sprintf(":%d", smartregProperties.Services.StorageService.Port))
}
