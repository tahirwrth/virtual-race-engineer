package ac

// UDP stream to Assetto Corsa
// translate stream data to desired TelemetryFrame format
import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"time"
	"virtual-race-engineer/internal/model"
)

type Adapter struct {
	addr string
}

func NewAdapter(addr string) *Adapter {
	return &Adapter{addr: addr}
}

// send operation to AC - opHandshake, opSubscribeUpdate, opDismiss
func sendOp(conn *net.UDPConn, op int32) error {
	var buf bytes.Buffer
	h := handshaker{Identifier: 1, Version: 1, OperationID: op}
	if err := binary.Write(&buf, binary.LittleEndian, &h); err != nil {
		return err
	}
	_, err := conn.Write(buf.Bytes())
	return err
}

// convert rtCarInfo into TelemetryFrame
func toUniversal(raw rtCarInfo) model.TelemetryFrame {
	return model.TelemetryFrame{
		Timestamp:     time.Now(),
		Source:        "assetto_corsa",
		Speed:         float64(raw.SpeedMs),
		LateralG:      float64(raw.AccGHorizontal),
		LongitudinalG: float64(raw.AccGFrontal),
		Throttle:      float64(raw.Gas),
		Brake:         float64(raw.Brake),
		Clutch:        float64(raw.Clutch),
		Steering:      float64(raw.Steer),
		Gear:          int(raw.Gear) - 1, // adjust so 1st = 1 instead of Neutral = 1
		RPM:           float64(raw.EngineRPM),
		WheelSlipRatio: [4]float64{
			float64(raw.SlipRatio[0]),
			float64(raw.SlipRatio[1]),
			float64(raw.SlipRatio[2]),
			float64(raw.SlipRatio[3]),
		},
	}
}

func (a *Adapter) Stream(ctx context.Context) (<-chan model.TelemetryFrame, error) {
	udpAddr, err := net.ResolveUDPAddr("udp", a.addr)
	if err != nil {
		return nil, err
	}

	conn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		return nil, err
	}

	// handshake
	if err := sendOp(conn, opHandshake); err != nil {
		conn.Close()
		return nil, err
	}

	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	resp := make([]byte, 408)
	if _, err := conn.Read(resp); err != nil {
		conn.Close()
		return nil, fmt.Errorf("No response from AC: %w", err)
	}

	// subscribe
	if err := sendOp(conn, opSubscribeUpdate); err != nil {
		conn.Close()
		return nil, err
	}
	conn.SetReadDeadline(time.Time{})

	out := make(chan model.TelemetryFrame, 128)

	// to-do: make goroutine to ingest udp stream without blocking
}
