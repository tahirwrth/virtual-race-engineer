package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"virtual-race-engineer/internal/adapter/ac"
	"virtual-race-engineer/internal/model"
)

func main() {
	// cancel on ctrl c
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// adapter i.e., Assetto Corsa
	var source model.Source = ac.NewAdapter("127.0.0.1:9996")

	fmt.Println("Connecting to source")
	frames, err := source.Stream(ctx)
	if err != nil {
		log.Fatalf("Failed to start stream: %v", err)
	}
	fmt.Println("Streaming TelemetryFrames. CTRL+C to stop.")

	// live data reading of a few vehicle parameters
	for frame := range frames {
		fmt.Printf("\r[%s] Speed: %5.1f m/s | LatG: %+5.2fg | LongG: %+5.2fg | Throttle: %3.0f%% | Brake: %3.0f%% | Gear: %2d",
			frame.Source, frame.Speed, frame.LateralG, frame.LongitudinalG, frame.Throttle*100, frame.Brake*100, frame.Gear)
	}

	fmt.Println("\nStream closed.")
}
