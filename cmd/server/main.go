package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"billing-service/internal/config"
	"billing-service/internal/handler"
	"billing-service/internal/middleware"
	"billing-service/internal/repository"
	"billing-service/internal/service"
	"billing-service/pkg/database"
	"billing-service/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()
	log := logger.New(cfg.Logger.Level)

	log.Info("Starting Billing Service", "version", "3.0.0")

	db, err := database.NewPostgresDB(&cfg.Database)
	if err != nil {
		log.WithError(err).Error("Failed to connect to database")
		os.Exit(1)
	}
	defer db.Close()

	log.Info("Connected to database successfully")

	if err := db.AutoMigrate(); err != nil {
		log.WithError(err).Error("Failed to auto-migrate database")
		os.Exit(1)
	}

	log.Info("Database migration completed")

	gin.SetMode(cfg.Server.GinMode)
	router := gin.New()

	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.HeadersMiddleware())
	router.Use(middleware.ValidationMiddleware())
	router.Use(middleware.ErrorHandler())

	v1 := router.Group("/billing/v3")
	v1.Use(middleware.AuthMiddleware())
	v1.Use(middleware.TenantMiddleware())

	bsRepo := repository.NewBusinessServiceRepository(db, log)
	bsService := service.NewBusinessServiceService(bsRepo, log)
	bsHandler := handler.NewBusinessServiceHandler(bsService, log)

	taxRepo := repository.NewTaxHeadRepository(db, log)
	taxService := service.NewTaxHeadService(taxRepo, bsRepo, log)
	taxHandler := handler.NewTaxHeadHandler(taxService, log)

	demandRepo := repository.NewDemandRepository(db, log)
	demandService := service.NewDemandService(demandRepo, bsRepo, taxRepo, log)
	demandHandler := handler.NewDemandHandler(demandService, log)

	v1.POST("/business-services", bsHandler.CreateBusinessServices)
	v1.GET("/business-services", bsHandler.SearchBusinessServices)
	v1.GET("/business-services/:code", bsHandler.GetBusinessServiceByCode)
	v1.PUT("/business-services/:code", bsHandler.UpdateBusinessService)
	v1.PATCH("/business-services/:code", bsHandler.PatchBusinessService)
	v1.DELETE("/business-services/:code", bsHandler.DeleteBusinessService)

	v1.POST("/tax-heads", taxHandler.CreateTaxHead)
	v1.GET("/tax-heads", taxHandler.SearchTaxHeads)
	v1.GET("/tax-heads/:code", taxHandler.GetTaxHeadByCode)
	v1.PUT("/tax-heads/:code", taxHandler.UpdateTaxHead)
	v1.PATCH("/tax-heads/:code", taxHandler.PatchTaxHead)
	v1.DELETE("/tax-heads/:code", taxHandler.DeleteTaxHead)

	v1.POST("/demands", demandHandler.CreateDemands)
	v1.PUT("/demands", demandHandler.UpdateDemands)
	v1.GET("/demands", demandHandler.SearchDemands)
	v1.GET("/demands/:id", demandHandler.GetDemandByID)
	v1.PATCH("/demands/:id", demandHandler.PatchDemand)
	v1.POST("/demands/:id:freeze", demandHandler.FreezeDemand)
	v1.POST("/demands/:id:cancel", demandHandler.CancelDemand)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"timestamp": time.Now().Format(time.RFC3339),
			"service":   "billing-service",
			"version":   "3.0.0",
		})
	})

	srv := &http.Server{
		Addr:         cfg.Server.Host + ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(cfg.Server.IdleTimeout) * time.Second,
	}

	go func() {
		log.Info("Starting HTTP server", "address", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.WithError(err).Error("Failed to start HTTP server")
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Server.ShutdownTimeout)*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.WithError(err).Error("Server forced to shutdown")
		os.Exit(1)
	}

	log.Info("Server exited cleanly")
}