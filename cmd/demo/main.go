package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/fpawel/go-swagger-multipart-streaming-repro/internal/experiment"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for _, mode := range []experiment.Mode{experiment.ModeCurrent, experiment.ModeStreaming} {
		fmt.Printf("\n=== %s ===\n", mode)
		result, err := experiment.Run(ctx, mode, os.Stdout)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s failed: %v\n", mode, err)
			os.Exit(1)
		}
		fmt.Printf("HTTP status: %d\n", result.HTTPStatus)
		fmt.Printf("application started while client was paused: %t\n", result.HandlerStartedWhilePause)
	}
}
