package boards

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

// Run against a dedicated Redis instance; only this test's namespaced keys are touched.
func redisFixture(t *testing.T) (*redis.Client, string, time.Time) {
	t.Helper()
	address := os.Getenv("TEST_REDIS_ADDR")
	if address == "" {
		t.Skip("set TEST_REDIS_ADDR for real Redis integration tests")
	}
	client := redis.NewClient(&redis.Options{Addr: address, MaxRetries: -1, ContextTimeoutEnabled: true, DialTimeout: time.Second, ReadTimeout: time.Second, WriteTimeout: time.Second})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		t.Fatal(err)
	}
	theme := fmt.Sprintf("cache_test_%d", time.Now().UnixNano())
	date := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		client.Del(ctx, boardCacheKey(theme, date))
		client.Close()
	})
	return client, theme, date
}

func TestRedisBoardMissHitExpiryAndPrivateSnapshot(t *testing.T) {
	client, theme, date := redisFixture(t)
	ctx := context.Background()
	board := testBoard()
	board.Theme, board.PlayDate = theme, date
	repo := &boardRepositoryStub{board: board}
	service := NewService(repo, repo, client, time.UTC)
	first, err := service.getBoardByDate(ctx, theme, date)
	if err != nil || first.DatasetVersion != board.DatasetVersion {
		t.Fatal(first, err)
	}
	key := boardCacheKey(theme, date)
	raw, err := client.Get(ctx, key).Result()
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid([]byte(raw)) || strings.Contains(raw, `"cells"`) || strings.Contains(raw, `"entity_ids"`) || strings.Contains(raw, `"rule_value"`) {
		t.Fatal("cache exposed private snapshot")
	}
	ttl, err := client.TTL(ctx, key).Result()
	if err != nil || ttl <= 0 || ttl > 24*time.Hour {
		t.Fatal(ttl, err)
	}
	calls := len(repo.requestedModes)
	repo.missingBoard = true
	cached, err := service.getBoardByDate(ctx, theme, date)
	if err != nil || len(repo.requestedModes) != calls || cached.DatasetVersion != first.DatasetVersion {
		t.Fatal("cache hit queried database", err)
	}
	if err := client.PExpire(ctx, key, time.Millisecond).Err(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for {
		exists, err := client.Exists(ctx, key).Result()
		if err != nil {
			t.Fatal(err)
		}
		if exists == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("key failed to expire")
		}
		time.Sleep(time.Millisecond)
	}
	repo.missingBoard = false
	if _, err := service.getBoardByDate(ctx, theme, date); err != nil || len(repo.requestedModes) != calls+1 {
		t.Fatal("expired cache did not reload", err)
	}
}

func TestRedisCorruptValueFallsBackToDatabase(t *testing.T) {
	client, theme, date := redisFixture(t)
	ctx := context.Background()
	if err := client.Set(ctx, boardCacheKey(theme, date), "invalid-json", time.Hour).Err(); err != nil {
		t.Fatal(err)
	}
	board := testBoard()
	board.PlayDate = date
	repo := &boardRepositoryStub{board: board}
	service := NewService(repo, repo, client, time.UTC)
	if _, err := service.getBoardByDate(ctx, theme, date); err != nil || len(repo.requestedModes) != 1 {
		t.Fatal("corrupt cache blocked database fallback", err)
	}
	raw, err := client.Get(ctx, boardCacheKey(theme, date)).Bytes()
	if err != nil || !json.Valid(raw) {
		t.Fatal("corrupt entry not replaced", err)
	}
}

func TestRedisFailureCooldownAndRecovery(t *testing.T) {
	client, theme, date := redisFixture(t)
	failed := redis.NewClient(&redis.Options{Addr: client.Options().Addr})
	failed.Close()
	board := testBoard()
	board.PlayDate = date
	repo := &boardRepositoryStub{board: board}
	service := NewService(repo, repo, failed, time.UTC)
	if _, err := service.getBoardByDate(context.Background(), theme, date); err != nil {
		t.Fatal(err)
	}
	if service.redisUnavailableUntil.Load() <= time.Now().UnixNano() {
		t.Fatal("failed Redis did not open circuit")
	}
	service.redis = client
	if _, err := service.getBoardByDate(context.Background(), theme, date); err != nil {
		t.Fatal(err)
	}
	if client.Exists(context.Background(), boardCacheKey(theme, date)).Val() != 0 {
		t.Fatal("Redis used during cooldown")
	}
	// Advance the cooldown without making this test wait five seconds.
	service.redisUnavailableUntil.Store(time.Now().Add(-time.Second).UnixNano())
	if _, err := service.getBoardByDate(context.Background(), theme, date); err != nil {
		t.Fatal(err)
	}
	if client.Exists(context.Background(), boardCacheKey(theme, date)).Val() != 1 {
		t.Fatal("Redis did not recover")
	}
	calls := len(repo.requestedModes)
	repo.missingBoard = true
	if _, err := service.getBoardByDate(context.Background(), theme, date); err != nil || len(repo.requestedModes) != calls {
		t.Fatal("recovered cache not used", err)
	}
}
