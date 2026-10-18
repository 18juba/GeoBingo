package service

import (
	"context"
	"github.com/redis/go-redis/v9"
	"testing"
	"time"
)

func TestAvailableDatesAlwaysReadsPublishedDates(t *testing.T) {
	repo := &boardRepositoryStub{dates: []time.Time{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}}
	// Even a broken Redis client must not participate in this mutable query.
	client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	defer client.Close()
	service := NewBoardService(repo, client, time.UTC)
	first, err := service.GetAvailableBoardDates(context.Background(), "geography")
	if err != nil || len(first.Dates) != 1 {
		t.Fatal(first, err)
	}
	repo.dates = append(repo.dates, time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC))
	second, err := service.GetAvailableBoardDates(context.Background(), "geography")
	if err != nil || len(second.Dates) != 2 {
		t.Fatal(second, err)
	}
	if service.redisUnavailableUntil.Load() != 0 {
		t.Fatal("dates query contacted Redis")
	}
}
