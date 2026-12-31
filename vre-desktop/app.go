package main

import (
	"context"
	"virtual-race-engineer/internal/adapter/ac"
	"virtual-race-engineer/internal/adapter/csv"
	"virtual-race-engineer/internal/model"
	"virtual-race-engineer/internal/recorder"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx        context.Context
	cancelFunc context.CancelFunc
	recorder   *recorder.CSVRecorder
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) startSource(src model.Source) string {
	streamCtx, cancel := context.WithCancel(a.ctx)
	frames, err := src.Stream(streamCtx)
	if err != nil {
		cancel()
		return "Error: " + err.Error()
	}
	a.cancelFunc = cancel

	go func() {
		for frame := range frames {
			if a.recorder != nil {
				_ = a.recorder.Write(frame)
			}

			runtime.EventsEmit(a.ctx, "telemetry", frame)
		}
		runtime.EventsEmit(a.ctx, "status", "Stopped")
	}()

	return "Streaming"
}

func (a *App) stopStream() {
	if a.cancelFunc != nil {
		a.cancelFunc()
		a.cancelFunc = nil
	}
}

// Func to record frames to CSV
// Windows save dialog for clean interface
func (a *App) StartRecording() string {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Save Telemetry Recording",
		DefaultFilename: "session.csv",
		Filters: []runtime.FileFilter{
			{DisplayName: "CSV Files (*.csv)", Pattern: "*.csv"},
		},
	})
	if err != nil || path == "" {
		return "Cancelled"
	}

	recorder, err := recorder.NewCSVRecorder(path)
	if err != nil {
		return "Error: " + err.Error()
	}
	a.recorder = recorder
	return "Recording to " + path
}

func (a *App) StopRecording() string {
	if a.recorder != nil {
		_ = a.recorder.Close()
		a.recorder = nil
		return "Recording Saved"
	}
	return "Not recorded"
}

// start Assetto Corsa connection
func (a *App) StartAC(address string) string {
	a.stopStream()
	return a.startSource(ac.NewAdapter(address))
}

// replay CSV file of telemetry
// Windows dialog to select file
func (a *App) Replay(speed float64) string {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Telemetry to Replay",
		Filters: []runtime.FileFilter{
			{DisplayName: "CSV Files (*.csv)", Pattern: "*.csv"},
		},
	})
	if err != nil || path == "" {
		return "Cancelled"
	}
	a.stopStream()
	return a.startSource(csv.NewAdapter(path, speed))
}
