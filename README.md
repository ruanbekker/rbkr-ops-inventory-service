# rbkr-ops-inventory-service

Inventory Service for Order Processing System (OPS)

## About

OPS is a hobby microservice architecture project for my own experiments in Go.

## Structure

The home repository that acts as the documentation for this project is available at:

- [rbkr-order-processing-system-microservices](https://github.com/ruanbekker/rbkr-order-processing-system-microservices)

Directory Structure:

```bash
├── cmd
│   └── api
│       └── main.go
├── Dockerfile
├── go.mod
├── go.sum
├── internal
│   ├── kafka
│   │   ├── consumer.go
│   │   └── producer.go
│   ├── redis
│   │   └── redis.go
│   └── service
│       └── inventory.go
├── Makefile
├── pkg
│   └── config
│       └── config.go
└── README.md
```

## Inventory Service

- Kafka consumer
- Redis integration
- Kafka producer (for result events)


