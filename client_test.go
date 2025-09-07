package adb

import (
	"context"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	if client.config.Host != "127.0.0.1" {
		t.Errorf("Expected host to be 127.0.0.1, got %s", client.config.Host)
	}

	if client.config.Port != 5557 {
		t.Errorf("Expected port to be 5557, got %d", client.config.Port)
	}
}

func TestClientConnect(t *testing.T) {
	// Note: This test requires an actual ADB server running
	client, err := NewClient()
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// This test will only pass if ADB server is running
	err = client.Connect(ctx)
	if err != nil {
		t.Skipf("ADB server not available: %v", err)
	}

	if !client.IsConnected(ctx) {
		t.Error("Expected client to be connected")
	}
}

func TestClientDisconnect(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Try to disconnect even if not connected
	err = client.Disconnect(ctx)
	if err != nil {
		t.Errorf("Disconnect should not fail when not connected: %v", err)
	}
}
