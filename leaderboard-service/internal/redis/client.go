package redis

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type Client = redis.Client

func NewClient(addr string, db int) *Client {
    return redis.NewClient(&redis.Options{
        Addr: addr,
        DB:   db,
    })
}

func UpdateScore(ctx context.Context, rdb *Client, gameID, userID string, delta float64) error {
    key := "leaderboard:" + gameID
    return rdb.ZIncrBy(ctx, key, delta, userID).Err()
}
