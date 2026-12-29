package csv

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"
	"virtual-race-engineer/internal/model"
)

// input recorded csv files and play them back

type Adapter struct {
	path  string
	speed float64 // change playback speed i.e.,  1 = normal, <1 is faster
}

func newAdapter(path string, speed float64) *Adapter {
	return &Adapter{path: path, speed: speed}
}

// parse row in CSV file into TelemetryFrame
func parseRow(row []string) (model.TelemetryFrame, error) {
	timestamp, err := time.Parse(time.RFC3339, row[0])
	if err != nil {
		return model.TelemetryFrame{}, err
	}

	parseF := func(i int) float64 {
		f, _ := strconv.ParseFloat(row[i], 64)
		return f
	}

	gear, _ := strconv.Atoi(row[10])
	return model.TelemetryFrame{
		Timestamp:      timestamp,
		Source:         "csv_replay",
		Speed:          parseF(2),
		LateralG:       parseF(3),
		LongitudinalG:  parseF(4),
		YawRate:        parseF(5),
		Throttle:       parseF(6),
		Brake:          parseF(7),
		Clutch:         parseF(8),
		Steering:       parseF(9),
		Gear:           gear,
		RPM:            parseF(11),
		WheelSlipRatio: [4]float64{parseF(12), parseF(13), parseF(14), parseF(15)},
		TyreCoreTemp:   [4]float64{parseF(16), parseF(17), parseF(18), parseF(19)},
		BrakeTemp:      [4]float64{parseF(20), parseF(21), parseF(22), parseF(23)},
	}, nil
}

func (a *Adapter) Stream(ctx context.Context) (<-chan model.TelemetryFrame, error) {
	file, err := os.Open(a.path)
	if err != nil {
		return nil, fmt.Errorf("failed to open CSV file: %w", err)
	}

	reader := csv.NewReader(file)
	out := make(chan model.TelemetryFrame)

	go func() {
		defer close(out)
		defer file.Close()

		var previousTime time.Time

		for {
			row, err := reader.Read()
			if err == io.EOF {
				return
			}
			if err != nil {
				return
			}

			frame, err := parseRow(row)
			if err != nil {
				continue
			}

			// scale replay speed so it matches 60hz reporting speed
			if a.speed > 0 && !previousTime.IsZero() {
				diff := frame.Timestamp.Sub(previousTime)
				if diff > 0 {
					sleep := time.Duration(float64(diff) / a.speed)
					timer := time.NewTimer(sleep)

					select {
					case <-ctx.Done():
						timer.Stop()
						return
					case <-timer.C:
					}
				}
			}
			previousTime = frame.Timestamp

			select {
			case <-ctx.Done():
				return
			case out <- frame:
			}
		}
	}()

	return out, nil
}
