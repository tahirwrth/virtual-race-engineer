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

// holds target address i.e., 127.0.0.1:9996 for AC
type Adapter struct {
	addr string
}

func NewAdapter(addr string) *Adapter {
	return &Adapter{addr: addr}
}

// send operation to AC - opHandshake, opSubscribeUpdate, opDismiss
// handshake and subscribe needed to get data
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

	// create socket
	conn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		return nil, err
	}

	// handshake
	if err := sendOp(conn, opHandshake); err != nil {
		conn.Close()
		return nil, err
	}
	// 5 sec handshake deadline, should be an immediate connection if AC active
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	resp := make([]byte, 408) // AC sends 408 bytes in handshake response
	if _, err := conn.Read(resp); err != nil {
		conn.Close()
		return nil, fmt.Errorf("No response from AC: %w", err)
	}

	// subscribe after AC handshake response, starting updates
	if err := sendOp(conn, opSubscribeUpdate); err != nil {
		conn.Close()
		return nil, err
	}
	conn.SetReadDeadline(time.Time{})

	// buffered pipe that can hold 128 frames, about 2s of info at 60hz
	// ideally computer fast enough to not allow buffer to saturate
	out := make(chan model.TelemetryFrame, 128)

	// goroutine that ingests data from Assetto Corsa UDP stream
	go func() {
		// stream closure handling
		defer close(out)
		defer func() {
			_ = sendOp(conn, opDismiss)
			conn.Close()
		}()

		buf := make([]byte, 512)
		var raw rtCarInfo

		for {
			select {
			case <-ctx.Done():
				return
			default:
				// 250ms timeout to allow for CTRL C
				conn.SetReadDeadline(time.Now().Add(250 * time.Millisecond))
				n, err := conn.Read(buf)
				if err != nil {
					if ne, ok := err.(net.Error); ok && ne.Timeout() {
						continue
					}
					return
				}

				// check for exact RTCarInfo struct size including C++ padding in bytes (328)
				if n < 328 {
					continue
				}

				// map bytes to rtCarInfo
				if err := binary.Read(bytes.NewBuffer(buf[:328]), binary.LittleEndian, &raw); err != nil {
					continue
				}

				select {
				case out <- toUniversal(raw): // send frame to buffered channel
				default: // if frame buffer full then frame is dropped
				}
			}
		}
	}()

	return out, nil
}
