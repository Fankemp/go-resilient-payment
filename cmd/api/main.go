package main

import (
	"flag"
	"log"
	"time"

	"github.com/Fankemp/go-resilient-payment/internal/config"
	"github.com/Fankemp/go-resilient-payment/internal/database"
	"github.com/Fankemp/go-resilient-payment/internal/handler"
	"github.com/Fankemp/go-resilient-payment/internal/integration/bank"
	"github.com/Fankemp/go-resilient-payment/internal/middleware"
	"github.com/Fankemp/go-resilient-payment/internal/repository"
	"github.com/Fankemp/go-resilient-payment/internal/service"
	"github.com/gin-gonic/gin"
)

func main() {
	migrateFlag := flag.Bool("migrate", false, "")
	flag.Parse()

	cfg := config.MustLoad()

	db, err := database.NewDB(&cfg.Postgres)
	if err != nil {
		log.Fatalf("Postgres init error: %v", err)
	}
	defer db.Close()

	if *migrateFlag {
		if err := db.Migrate(); err != nil {
			log.Fatalf("Migration error: %v", err)
		}
		return
	}

	rdb, err := database.NewRedisClient(&cfg.Redis)
	if err != nil {
		log.Fatalf("Redis init error: %v", err)
	}
	defer rdb.Close()

	bankClient := bank.NewClient(cfg.Bank.URL, time.Duration(cfg.Bank.Timeout)*time.Second)
	orderRepo := repository.NewOrderRepository(db.SQL)
	paymentSvc := service.NewPaymentService(orderRepo, rdb, bankClient)
	paymentHandler := handler.NewPaymentHandler(paymentSvc)

	if cfg.Env == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	r.POST("/pay", middleware.Idempotency(rdb), paymentHandler.Pay)

	log.Printf("Server started on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Server run error: %v", err)
	}
}
