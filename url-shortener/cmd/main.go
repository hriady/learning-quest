package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/hriady/url-shortener/internal/config"
	http_app "github.com/hriady/url-shortener/internal/delivery/http"
	url_mapping_handler "github.com/hriady/url-shortener/internal/delivery/http/handler/url_mapping"
	user_handler "github.com/hriady/url-shortener/internal/delivery/http/handler/user"
	"github.com/hriady/url-shortener/internal/infrastructure/cache"
	"github.com/hriady/url-shortener/internal/infrastructure/database"
	analytic_repository "github.com/hriady/url-shortener/internal/repository/analytic"
	url_mapping_repository "github.com/hriady/url-shortener/internal/repository/url_mapping"
	user_repository "github.com/hriady/url-shortener/internal/repository/user"
	analytic_service "github.com/hriady/url-shortener/internal/service/analytic"
	url_mapping_service "github.com/hriady/url-shortener/internal/service/url_mapping"
	user_service "github.com/hriady/url-shortener/internal/service/user"
	"github.com/hriady/url-shortener/pkg/logger"
)

func main() {
	// Load Config
	cfg, err := config.Load("")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Init Logger
	loggerCfg := logger.Config{
		Output:      os.Stdout,
		MinLevel:    logger.ParseLevel(cfg.Logging.Level),
		EnableColor: cfg.Logging.EnableColor,
		EnableJSON:  cfg.Logging.Format == "json",
	}
	logger.InitDefault(loggerCfg)

	appLogger := logger.GetDefault()

	appLogger.Info("application starting", logger.Fields{
		"name": cfg.App.Name,
		"env":  cfg.App.Env,
		"port": cfg.App.Port,
	})

	// Init Database Pool
	dbPool, err := database.NewPool(cfg.Database, appLogger)
	if err != nil {
		appLogger.Fatal("failed to initialize database pool", logger.Fields{"error": err})
	}
	defer database.ClosePool(dbPool, appLogger)

	// Init Redis
	redisClient, err := cache.NewClient(cfg.Redis, appLogger)
	if err != nil {
		appLogger.Fatal("failed to initialize redis client", logger.Fields{"error": err})
	}
	defer redisClient.Close()

	// Init Router
	router := http_app.NewRouter(appLogger, cfg)
	router.InitMiddleware()

	// Init Repositories
	userRepo := user_repository.NewPostgresRepository(dbPool, appLogger)
	urlMappingRepo := url_mapping_repository.NewPostgresRepository(dbPool, appLogger)
	analyticRepo := analytic_repository.NewPostgresRepository(dbPool, appLogger)

	// Init Service
	userService := user_service.NewService(userRepo, appLogger, cfg.Auth)
	analyticService := analytic_service.NewService(analyticRepo, appLogger)
	urlMappingService := url_mapping_service.NewService(urlMappingRepo, analyticService, redisClient, appLogger)

	// Init Handler
	userHandler := user_handler.NewHandler(userService, appLogger)
	urlMappingHandler := url_mapping_handler.NewHandler(urlMappingService, appLogger)

	// Register Handler
	router.RegisterHandler(userHandler)
	router.RegisterHandler(urlMappingHandler)

	// Register Routes
	router.InitRoutes()

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.App.Port),
		Handler: router.GetMux(),
	}

	// graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	go func() {
		appLogger.Info(fmt.Sprintf("starting HTTP server on port %d", cfg.App.Port), nil)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			appLogger.Fatal("failed to start HTTP server", logger.Fields{"error": err})
		}
	}()

	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	appLogger.Info("shutting down server...", nil)

	if err := server.Shutdown(shutdownCtx); err != nil {
		appLogger.Fatal("server forced to shutdown", logger.Fields{"error": err})
	}

	appLogger.Info("server exited successfully", nil)
}
