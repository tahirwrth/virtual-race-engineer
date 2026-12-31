package main

import (
	"context"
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
