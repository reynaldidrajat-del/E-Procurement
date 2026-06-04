package redis

import (
	"context"
	"testing"
	"time"

	"github.com/nicofx/e-procurement/backend/pkg/config"
)

func TestNewClient_InvalidAddress(t *testing.T) {
	cfg := config.RedisConfig{
		Host:     "invalid-host-that-does-not-exist",
		Port:     63790,
		Password: "",
		DB:       0,
	}

	_, err := NewClient(cfg)
	if err == nil {
		t.Fatal("expected error when connecting to invalid Redis address, got nil")
	}
}

func TestNewClient_Success(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	cfg := config.RedisConfig{
		Host:     "127.0.0.1",
		Port:     6379,
		Password: "",
		DB:       15, // Use DB 15 for testing to avoid conflicts
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Skipf("Redis not available, skipping: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	// Test Ping / HealthCheck
	if err := client.HealthCheck(ctx); err != nil {
		t.Fatalf("HealthCheck failed: %v", err)
	}

	// Test Set and Get
	key := "test:redis:key"
	value := "hello-redis"
	if err := client.Set(ctx, key, value, 10*time.Second); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, err := client.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got != value {
		t.Fatalf("expected %q, got %q", value, got)
	}

	// Test Exists
	exists, err := client.Exists(ctx, key)
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}
	if !exists {
		t.Fatal("expected key to exist")
	}

	// Test Del
	if err := client.Del(ctx, key); err != nil {
		t.Fatalf("Del failed: %v", err)
	}

	exists, err = client.Exists(ctx, key)
	if err != nil {
		t.Fatalf("Exists after Del failed: %v", err)
	}
	if exists {
		t.Fatal("expected key to not exist after deletion")
	}
}

func TestRedisConfig_Addr(t *testing.T) {
	cfg := config.RedisConfig{
		Host: "localhost",
		Port: 6379,
	}

	expected := "localhost:6379"
	if got := cfg.Addr(); got != expected {
		t.Fatalf("expected %q, got %q", expected, got)
	}
}
