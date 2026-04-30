package service

import (
	"encoding/json"
	"log"

	"github.com/ruanbekker/rbkr-ops-inventory-service/internal/kafka"
	"github.com/ruanbekker/rbkr-ops-inventory-service/internal/redis"
)

type InventoryService struct {
	redis    *redis.Client
	producer *kafka.Producer
}

type OrderCreatedEvent struct {
	OrderID   string `json:"order_id"`
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

func New(redis *redis.Client, producer *kafka.Producer) *InventoryService {
	return &InventoryService{
		redis:    redis,
		producer: producer,
	}
}

func (s *InventoryService) HandleOrderCreated(msg []byte) {
	var event OrderCreatedEvent

	if err := json.Unmarshal(msg, &event); err != nil {
		log.Println("failed to parse event:", err)
		return
	}

	stock, err := s.redis.GetStock(event.ProductID)
	if err != nil {
		log.Println("redis error:", err)
		return
	}

	if stock >= event.Quantity {
		_ = s.redis.DecreaseStock(event.ProductID, event.Quantity)

		s.producer.Publish("order_reserved", map[string]interface{}{
			"order_id": event.OrderID,
			"status":   "reserved",
		})

		log.Println("order reserved:", event.OrderID)
	} else {
		s.producer.Publish("order_failed", map[string]interface{}{
			"order_id": event.OrderID,
			"reason":   "out_of_stock",
		})

		log.Println("order failed:", event.OrderID)
	}
}
