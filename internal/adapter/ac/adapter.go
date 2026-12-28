package ac

// UDP stream to Assetto Corsa
// translate stream data to desired TelemetryFrame format
import (
	"bytes"
	"encoding/binary"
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
