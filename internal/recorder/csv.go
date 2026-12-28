package recorder

// dump TelemetryFrame into csv
import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
)

type CSVRecorder struct {
	file   *os.File
	writer *csv.Writer
}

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

// add write func

func (cr *CSVRecorder) Close() error {
	cr.writer.Flush()
	if err := cr.writer.Error(); err != nil {
		cr.file.Close()
		return err
	}
	return cr.file.Close()
}
