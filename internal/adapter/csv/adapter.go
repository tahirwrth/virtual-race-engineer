package csv

import "virtual-race-engineer/internal/model"

// input recorded csv files and play them back

type Adapter struct {
	path  string
	speed float64 // change playback speed i.e.,  1 = normal, 0 is super speed
}

func newAdapter(path string, speed float64) *Adapter {
	return &Adapter{path: path, speed: speed}
}

// parse row in CSV file into TelemetryFrame
func parseRow(row []string) (model.TelemetryFrame, error) {

}
