package main

import (
	"log"

	"github.com/ruanbekker/rbkr-ops-inventory-service/internal/kafka"
	"github.com/ruanbekker/rbkr-ops-inventory-service/internal/redis"
	"github.com/ruanbekker/rbkr-ops-inventory-service/internal/service"
	"github.com/ruanbekker/rbkr-ops-inventory-service/pkg/config"
)

func main() {
	cfg := config.Load()

	redisClient := redis.New(cfg.RedisAddr)
	producer := kafka.NewProducer(cfg.KafkaBrokers)
	consumer := kafka.NewConsumer(cfg.KafkaBrokers)

	svc := service.New(redisClient, producer)

	log.Println("inventory-service started...")

	consumer.Start(svc.HandleOrderCreated)
}
