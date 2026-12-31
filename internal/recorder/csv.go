package recorder

// dump TelemetryFrame into csv
import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
	"virtual-race-engineer/internal/model"
)

type CSVRecorder struct {
	file   *os.File
	writer *csv.Writer
}

// all headings / categories of data in telemetry frame
var header = []string{
	"timestamp", "source",
	"speed", "lat_g", "lon_g", "yaw_rate",
	"throttle", "brake", "clutch", "steering", "gear", "rpm",
	"slip_fl", "slip_fr", "slip_rl", "slip_rr",
	"tyre_temp_fl", "tyre_temp_fr", "tyre_temp_rl", "tyre_temp_rr",
	"brake_temp_fl", "brake_temp_fr", "brake_temp_rl", "brake_temp_rr",
}

func NewCSVRecorder(path string) (*CSVRecorder, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	file, err := os.Create(path)
	if err != nil {
		return nil, err
	}

	writer := csv.NewWriter(file)
	if err := writer.Write(header); err != nil {
		file.Close()
		return nil, err
	}

	return &CSVRecorder{file: file, writer: writer}, nil
}

func (wr *CSVRecorder) Write(frame model.TelemetryFrame) error {
	f64 := func(v float64) string { return strconv.FormatFloat(v, 'f', 6, 64) }

	// all data from TelemetryFrame in row
	row := []string{
		frame.Timestamp.Format(time.RFC3339Nano),
		frame.Source,
		f64(frame.Speed),
		f64(frame.LateralG),
		f64(frame.LongitudinalG),
		f64(frame.YawRate),
		f64(frame.Throttle),
		f64(frame.Brake),
		f64(frame.Clutch),
		f64(frame.Steering),
		strconv.Itoa(frame.Gear),
		f64(frame.RPM),
		f64(frame.WheelSlipRatio[0]),
		f64(frame.WheelSlipRatio[1]),
		f64(frame.WheelSlipRatio[2]),
		f64(frame.WheelSlipRatio[3]),
		f64(frame.TyreCoreTemp[0]),
		f64(frame.TyreCoreTemp[1]),
		f64(frame.TyreCoreTemp[2]),
		f64(frame.TyreCoreTemp[3]),
		f64(frame.BrakeTemp[0]),
		f64(frame.BrakeTemp[1]),
		f64(frame.BrakeTemp[2]),
		f64(frame.BrakeTemp[3]),
	}

	return wr.writer.Write(row)
}

func (cr *CSVRecorder) Close() error {
	cr.writer.Flush()
	if err := cr.writer.Error(); err != nil {
		cr.file.Close()
		return err
	}
	return cr.file.Close()
}
