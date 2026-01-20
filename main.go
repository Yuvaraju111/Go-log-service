package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"go-log-service/internal/controller"
	"go-log-service/internal/queue"
	"go-log-service/internal/repository"
	"go-log-service/internal/service"
)

func main() {

	/* =======================
	   MongoDB Connection
	   ======================= */
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mongoURI := "mongodb://localhost:27017"
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatal("❌ MongoDB connection failed:", err)
	}
	log.Println("✅ Connected to MongoDB")

	/* =======================
	   Databases
	   ======================= */
	adminDB := client.Database("go_demo")
	authnDB := client.Database("authn_log")

	/* =======================
	   Repositories
	   ======================= */
	adminRepo := repository.NewAdminAuditRepository(adminDB)
	authnRepo := repository.NewAuthnAuditRepository(authnDB)

	/* =======================
	   Services
	   ======================= */
	adminService := service.NewAdminLogService(adminRepo)
	authnService := service.NewAuthnLogService(authnRepo)

	// ✅ FIX: create Authn PAGE service
	authnPageService := service.NewAuthnLogPageService(authnRepo)

	/* =======================
	   Kafka Consumers
	   ======================= */
	brokers := []string{"localhost:9092"}
	groupID := "kyc-logs"

	// Admin Kafka consumer
	adminTopic := "admin-logs-topic"
	adminConsumer, err := queue.NewAdminLogConsumer(
		brokers,
		groupID,
		adminTopic,
		adminService,
	)
	if err != nil {
		log.Fatal("❌ Admin Kafka consumer init failed:", err)
	}

	// Authn Kafka consumer
	authnTopic := "auth-logs-topic"
	authnConsumer := queue.NewAuthnLogConsumer(authnService)

	kafkaCtx, kafkaCancel := context.WithCancel(context.Background())

	go adminConsumer.Start(kafkaCtx)
	go authnConsumer.Start(brokers, authnTopic, groupID)

	log.Println("✅ Kafka consumers started")

	/* =======================
	   HTTP Server
	   ======================= */
	router := gin.Default()

	// Admin APIs
	adminController := controller.NewAdminLogController(adminService)
	admin := router.Group("/admin-log/api")
	{
		admin.POST("/audit-logs/:page", adminController.PostAuditLogsByFilters)
		admin.GET("/audit-logs/:page", adminController.GetAuditLogsByFilters)
	}

	// ✅ FIXED Authn APIs (pageService injected)
	authnController := controller.NewAuthnLogController(
		authnService,
		authnPageService,
	)
	authn := router.Group("/authn-log/api")
	{
		authn.POST("/audit-logs/:page", authnController.PostAuthnLogs)
		authn.GET("/audit-logs/:page", authnController.GetAuthnLogs)
	}

	go func() {
		if err := router.Run(":8080"); err != nil {
			log.Fatal("❌ HTTP server failed:", err)
		}
	}()

	log.Println("🚀 Server running on :8080")

	/* =======================
	   Graceful Shutdown
	   ======================= */
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down application")

	kafkaCancel()
	adminConsumer.Close()
	client.Disconnect(context.Background())

	log.Println("✅ Shutdown complete")
}
