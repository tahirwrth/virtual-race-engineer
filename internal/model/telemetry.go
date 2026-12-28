package model

import "context"

// Universal frame of car data
// Inputs from various sources i.e., Assetto Corsa, CANBUS, converted to match this
type TelemetryFrame struct {
	// time
	// data source i.e., AC
	// kinematics i.e., speeds, directional g forces
	// driver inputs i.e., throttle, brake, steering
	// tyre speeds

}

// Interface that all telemetry inputs need to implement
type Source interface {
	Stream(ctx context.Context) (<-chan TelemetryFrame, error)
}
