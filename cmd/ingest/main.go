package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"virtual-race-engineer/internal/adapter/ac"
	"virtual-race-engineer/internal/adapter/csv"
	"virtual-race-engineer/internal/model"
	"virtual-race-engineer/internal/recorder"
)

func main() {
	recordingPath := flag.String("record", "", "path to recording CSV file of telemetry (optional)")
	replayPath := flag.String("replay", "", "path to replay CSV file of telemetry (optional)")
	replaySpeed := flag.Float64("speed", 1.0, "replay speed multiplier (default is 1.0)")
	acAddress := flag.String("address", "127.0.0.1:9996", "address to Assetto Corsa telemetry")
	flag.Parse()

	// cancel on ctrl c
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	//// adapter i.e., Assetto Corsa
	//var source model.Source = ac.NewAdapter("127.0.0.1:9996")

	// select telemetry
	var source model.Source
	// if replay path provided, assume replay
	if *replayPath != "" {
		fmt.Printf("Loading replay")
		source = csv.NewAdapter(*replayPath, *replaySpeed)
	} else { // else assume Assetto Corsa live
		fmt.Printf("Getting telemetry from Assetto Corsa")
		source = ac.NewAdapter(*acAddress)
	}

	frames, err := source.Stream(ctx)
	if err != nil {
		log.Fatalf("Failed to start stream: %v", err)
	}

	// check if recording is enabled
	var record *recorder.CSVRecorder
	if *recordingPath != "" {
		record, err = recorder.NewCSVRecorder(*recordingPath)
		if err != nil {
			log.Fatalf("Failed to create CSV recording: %v", err)
		}
		defer func() {
			if err := record.Close(); err != nil {
				log.Printf("Failed to close CSV recording: %v", err)
			} else {
				fmt.Printf("Saved CSV recording to: %s\n", *recordingPath)
			}
		}()
		fmt.Printf("Recording live telemetry to %s\n", *recordingPath)
	}

	fmt.Println("Streaming TelemetryFrames. CTRL+C to stop.")

	// live or replay data reading of a few vehicle parameters
	// add telemetry frame number to every log
	count := 0
	for frame := range frames {
		if record != nil {
			if err := record.Write(frame); err != nil {
				log.Fatalf("Failed to write CSV recording: %v", err)
			}
		}
		count++
		fmt.Printf("\r[%s] #%d | Speed: %5.1f m/s | LatG: %+5.2fg | LongG: %+5.2fg | Throttle: %3.0f%% | Brake: %3.0f%% | Gear: %2d",
			frame.Source, count, frame.Speed, frame.LateralG, frame.LongitudinalG, frame.Throttle*100, frame.Brake*100, frame.Gear)
	}

	fmt.Println("\nStream closed.")
}
