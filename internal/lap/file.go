package lap

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"time"

	"github.com/umenovrauan/kodama/internal/telemetry"
)

func Write(w io.Writer, frames []telemetry.Frame) error {
	cw := csv.NewWriter(w)

	row := make([]string, len(columns))
	for i, c := range columns {
		row[i] = c.name
	}
	if err := cw.Write(row); err != nil {
		return err
	}

	var start time.Time
	if len(frames) > 0 {
		start = frames[0].At
	}
	for _, f := range frames {
		f.At = time.Time{}.Add(f.At.Sub(start))
		for i, c := range columns {
			row[i] = c.format(&f)
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}

	cw.Flush()
	return cw.Error()
}

func Read(r io.Reader) ([]telemetry.Frame, error) {
	rows, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("lap: %w", err)
	}
	if len(rows) == 0 {
		return nil, errors.New("lap: file is empty")
	}

	header := rows[0]
	index := make([]int, len(columns))
	for i, c := range columns {
		index[i] = slices.Index(header, c.name)
		if index[i] < 0 && c.required {
			return nil, fmt.Errorf("lap: not a lap file: missing column %q", c.name)
		}
	}

	frames := make([]telemetry.Frame, len(rows)-1)
	for i, row := range rows[1:] {
		for j, c := range columns {
			if index[j] < 0 {
				continue
			}
			if err := c.parse(&frames[i], row[index[j]]); err != nil {
				return nil, fmt.Errorf("lap: line %d, column %q: %w", i+2, c.name, err)
			}
		}
	}
	return frames, nil
}

func ReadFile(path string) ([]telemetry.Frame, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Read(f)
}

func Finish(frames []telemetry.Frame) telemetry.Frame {
	var finish telemetry.Frame
	for i, f := range frames {
		if i == 0 || f.LapTime >= finish.LapTime {
			finish = f
		}
	}
	return finish
}
