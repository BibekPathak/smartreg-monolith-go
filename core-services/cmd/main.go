// Package main provides the entry point for the SmartReg core services application.
//
//	Schemes: http, https
//	Host: localhost:8080
//	BasePath: /api/v1
//	Version: 1.0.0
//
//	Consumes:
//	- application/json
//
//	Produces:
//	- application/json
//
// swagger:meta
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/smarbltech/smartreg-monolith-go/core-services/internal/controller"
	"github.com/smarbltech/smartreg-monolith-go/core-services/internal/services/business_solution"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/config"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/logger"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/middleware"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/services/user_service"
	"github.com/smarbltech/smartreg-monolith-go/stomp/server"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/smarbltech/smartreg-monolith-go/core-services/docs"
)

//	@title			Smartreg Core Services
//	@version		1.0
//
//	@description	Core Services For Smartreg
//
//	@contact.name	Smarbl Technologies
//	@contact.email	contact@smarbl.com
//	@contact.url	https://smarbl.com
//
//	@tag.name		Current User
//
//	@tag.name		Business Solution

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

	// initialize services
	userService := user_service.NewUserService(&user_service.UserServiceDeps{
		SmartregProperties: smartregProperties,
		DB:                 pool,
	})
	logger.Log.Info("User Service Initialized")

	bussSolutionService := business_solution.NewBusinessSolutionService(&business_solution.BusinessSolutionServiceDeps{
		SmartregProperties: smartregProperties,
		DB:                 pool,
	})
	logger.Log.Info("Business Solution Service Initialized")

	// initialize gin and api router
	// add skip paths to disable auth check for certain APIs
	engine := gin.Default()
	skipPaths := []string{"/auth"}
	apiRouter := engine.Group("/api/v1", middleware.AuthMiddleware(smartregProperties.Security.Jwt.SecretKey, skipPaths...))

	// initialize controllers
	_ = controller.NewCurrentUserController(&controller.CurrentUserControllerDeps{
		ApiRouter:          apiRouter,
		SmartregProperties: smartregProperties,
		UserService:        userService,
	})
	logger.Log.Infof("Current User Controller Initialized")

	_ = controller.NewBusinessSolutionController(&controller.BusinessSolutionControllerDeps{
		ApiRouter:          apiRouter,
		Service:            bussSolutionService,
		SmartregProperties: smartregProperties,
	})
	logger.Log.Infof("Business Solution Controller Initialized")

	engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	logger.Log.Info()

	// engine.GET("/ws/notifications/info", func(ctx *gin.Context) { ctx.AbortWithStatus(200) })
	engine.GET("/ws/notifications/*any", func(c *gin.Context) { c.Set("Access-Control-Allow-Origin", "*") }, server.StompHandler)
	engine.Run(":8080")
}
