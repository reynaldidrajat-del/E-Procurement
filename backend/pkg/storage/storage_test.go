package storage

import (
	"testing"
	"time"

	"github.com/nicofx/e-procurement/backend/pkg/config"
)

func TestClampExpiry_Zero(t *testing.T) {
	cfg := config.S3Config{
		SignedURLExpiry: 15 * time.Minute,
	}
	client := &Client{signedURLExpiry: cfg.SignedURLExpiry}

	got := client.clampExpiry(0)
	if got != 15*time.Minute {
		t.Fatalf("expected default 15m, got %v", got)
	}
}

func TestClampExpiry_Negative(t *testing.T) {
	client := &Client{signedURLExpiry: 15 * time.Minute}

	got := client.clampExpiry(-5 * time.Minute)
	if got != 15*time.Minute {
		t.Fatalf("expected default 15m for negative input, got %v", got)
	}
}

func TestClampExpiry_BelowMin(t *testing.T) {
	client := &Client{signedURLExpiry: 15 * time.Minute}

	got := client.clampExpiry(2 * time.Minute)
	if got != MinSignedURLExpiry {
		t.Fatalf("expected min %v, got %v", MinSignedURLExpiry, got)
	}
}

func TestClampExpiry_AboveMax(t *testing.T) {
	client := &Client{signedURLExpiry: 15 * time.Minute}

	got := client.clampExpiry(120 * time.Minute)
	if got != MaxSignedURLExpiry {
		t.Fatalf("expected max %v, got %v", MaxSignedURLExpiry, got)
	}
}

func TestClampExpiry_WithinRange(t *testing.T) {
	client := &Client{signedURLExpiry: 15 * time.Minute}

	tests := []struct {
		name     string
		input    time.Duration
		expected time.Duration
	}{
		{"exactly min", 5 * time.Minute, 5 * time.Minute},
		{"exactly max", 60 * time.Minute, 60 * time.Minute},
		{"mid range", 30 * time.Minute, 30 * time.Minute},
		{"10 minutes", 10 * time.Minute, 10 * time.Minute},
		{"45 minutes", 45 * time.Minute, 45 * time.Minute},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := client.clampExpiry(tt.input)
			if got != tt.expected {
				t.Fatalf("expected %v, got %v", tt.expected, got)
			}
		})
	}
}

func TestNewClient_InvalidConfig(t *testing.T) {
	// Test with an unreachable endpoint - NewClient should still succeed
	// since it only creates the client, doesn't connect immediately.
	cfg := config.S3Config{
		Endpoint:       "http://invalid-endpoint:9999",
		Region:         "us-east-1",
		Bucket:         "test-bucket",
		AccessKeyID:    "test-key",
		SecretAccessKey: "test-secret",
		UseSSL:         false,
		ForcePathStyle: true,
		SignedURLExpiry: 15 * time.Minute,
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("NewClient should not fail on creation: %v", err)
	}
	if client == nil {
		t.Fatal("expected non-nil client")
	}
	if client.bucket != "test-bucket" {
		t.Fatalf("expected bucket 'test-bucket', got %q", client.bucket)
	}
	if client.signedURLExpiry != 15*time.Minute {
		t.Fatalf("expected signedURLExpiry 15m, got %v", client.signedURLExpiry)
	}
}

func TestNewClient_DefaultExpiry(t *testing.T) {
	cfg := config.S3Config{
		Endpoint:       "http://localhost:9000",
		Region:         "us-east-1",
		Bucket:         "test-bucket",
		AccessKeyID:    "test-key",
		SecretAccessKey: "test-secret",
		UseSSL:         false,
		ForcePathStyle: true,
		SignedURLExpiry: 0, // Zero means use default
	}

	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	if client.signedURLExpiry != DefaultSignedURLExpiry {
		t.Fatalf("expected default expiry %v, got %v", DefaultSignedURLExpiry, client.signedURLExpiry)
	}
}

func TestConstants(t *testing.T) {
	if MinSignedURLExpiry != 5*time.Minute {
		t.Fatalf("expected MinSignedURLExpiry 5m, got %v", MinSignedURLExpiry)
	}
	if MaxSignedURLExpiry != 60*time.Minute {
		t.Fatalf("expected MaxSignedURLExpiry 60m, got %v", MaxSignedURLExpiry)
	}
	if DefaultSignedURLExpiry != 15*time.Minute {
		t.Fatalf("expected DefaultSignedURLExpiry 15m, got %v", DefaultSignedURLExpiry)
	}
}
