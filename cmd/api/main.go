package main

import (
	"log"
	"net/http"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/ruanbekker/rbkr-ops-inventory-service/internal/kafka"
	"github.com/ruanbekker/rbkr-ops-inventory-service/internal/redis"
	"github.com/ruanbekker/rbkr-ops-inventory-service/internal/service"
	"github.com/ruanbekker/rbkr-ops-inventory-service/pkg/config"
	"github.com/ruanbekker/rbkr-ops-inventory-service/internal/metrics"
)

func main() {
	cfg := config.Load()

	redisClient := redis.New(cfg.RedisAddr)
	producer := kafka.NewProducer(cfg.KafkaBrokers)
	consumer := kafka.NewConsumer(cfg.KafkaBrokers)

	svc := service.New(redisClient, producer)

	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Println("metrics server running on :2112")
		if err := http.ListenAndServe(":2112", nil); err != nil {
			log.Fatalf("metrics server failed: %v", err)
		}
	}()

	metrics.Init()
	
	log.Println("inventory-service started...")

	consumer.Start(svc.HandleOrderCreated)
}
