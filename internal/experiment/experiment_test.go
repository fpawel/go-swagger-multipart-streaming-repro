package experiment

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestCurrentBinderDoesNotStartApplicationDuringClientPause(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := Run(ctx, ModeCurrent, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.HTTPStatus != http.StatusNoContent {
		t.Fatalf("unexpected status: %d", result.HTTPStatus)
	}
	if result.HandlerStartedWhilePause {
		t.Fatal("application handler started before the multipart body was completed")
	}
}

func TestStreamingPOCStartsApplicationDuringClientPause(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := Run(ctx, ModeStreaming, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.HTTPStatus != http.StatusNoContent {
		t.Fatalf("unexpected status: %d", result.HTTPStatus)
	}
	if !result.HandlerStartedWhilePause {
		t.Fatal("application handler did not start while the client was paused")
	}
}
