package model

import (
	"context"
	"time"
)

// Universal frame of car data
// Inputs from various sources i.e., Assetto Corsa, CANBUS, converted to match this
type TelemetryFrame struct {
	// time
	Timestamp time.Time

	// data source i.e., AC
	Source string

	// kinematics
	Speed         float64 // forward, m/s
	LateralG      float64 // acceleration, G
	LongitudinalG float64 // acceleration, G
	YawRate       float64 // yaw, rad/s

	// driver inputs
	// 0.0 - 1.0
	Throttle float64
	Brake    float64
	Clutch   float64

	Steering float64 // degrees
	Gear     int
	RPM      float64

	// tyre speeds
	// take slip ratio - more universal metric rather than raw speeds
	WheelSlipRatio [4]float64
	TyreCoreTemp   [4]float64
	BrakeTemp      [4]float64
}

// Interface that all telemetry inputs need to implement
type Source interface {
	Stream(ctx context.Context) (<-chan TelemetryFrame, error)
}
