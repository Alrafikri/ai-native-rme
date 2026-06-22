package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/anomalyco/ai-native-rme/internal/handler"
	"github.com/anomalyco/ai-native-rme/internal/middleware"
	"github.com/anomalyco/ai-native-rme/internal/repository"
	"github.com/anomalyco/ai-native-rme/internal/service"
	"github.com/anomalyco/ai-native-rme/pkg/utils"
)

func main() {
	cfg := utils.Load()

	// Database
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DB.DSN)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Database connected")

	// Store
	store := repository.NewStore(pool)

	// Services
	authService := service.NewAuthService(store, cfg.JWT.Secret, cfg.JWT.Expiration)
	patientService := service.NewPatientService(store)
	appointmentService := service.NewAppointmentService(store)
	mrService := service.NewMedicalRecordService(store)

	// Handlers
	authHandler := handler.NewAuthHandler(authService)
	patientHandler := handler.NewPatientHandler(patientService)
	appointmentHandler := handler.NewAppointmentHandler(appointmentService, store)
	mrHandler := handler.NewMedicalRecordHandler(mrService)
	billingHandler := handler.NewBillingHandler(store)
	inventoryHandler := handler.NewInventoryHandler(store)

	// Router
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "ai-native-rme"})
	})

	// API v1
	v1 := r.Group("/api/v1")
	{
		// Public routes
		v1.POST("/auth/login", authHandler.Login)

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
		protected.Use(middleware.TenantMiddleware())
		{
			// Auth
			protected.GET("/auth/me", authHandler.Me)

			// Patients
			protected.GET("/patients", patientHandler.Search)
			protected.POST("/patients", patientHandler.Create)
			protected.GET("/patients/:id", patientHandler.GetByID)

			// Doctors
			protected.GET("/doctors", appointmentHandler.ListDoctors)

			// Appointments
			protected.GET("/appointments", appointmentHandler.ListByDate)
			protected.POST("/appointments", appointmentHandler.Create)
			protected.PUT("/appointments/:id/status", appointmentHandler.UpdateStatus)

			// Encounters & Medical Records
			protected.POST("/encounters", mrHandler.StartEncounter)
			protected.GET("/encounters/:id", mrHandler.GetEncounter)
			protected.POST("/encounters/:id/soap", mrHandler.SaveSOAP)
			protected.POST("/encounters/:id/complete", mrHandler.CompleteEncounter)

			// Billing
			protected.GET("/invoices", billingHandler.List)
			protected.GET("/invoices/:id", billingHandler.GetByID)
			protected.POST("/invoices/:id/pay", billingHandler.Pay)

			// Inventory
			protected.GET("/inventory", inventoryHandler.List)
			protected.POST("/inventory", inventoryHandler.Create)
		}
	}

	// Server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.App.Port),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	log.Printf("Server running on port %s", cfg.App.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced shutdown: %v", err)
	}
	log.Println("Server stopped")
}
