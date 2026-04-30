package redis

import (
	"context"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

type Client struct {
	rdb *redis.Client
}

func New(addr string) *Client {
	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	return &Client{rdb: rdb}
}

func (c *Client) GetStock(productID string) (int, error) {
	val, err := c.rdb.Get(ctx, productID).Int()
	if err == redis.Nil {
		return 0, nil
	}
	return val, err
}

func (c *Client) DecreaseStock(productID string, qty int) error {
	return c.rdb.DecrBy(ctx, productID, int64(qty)).Err()
}
