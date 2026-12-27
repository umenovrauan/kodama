package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/umenovrauan/kodama/internal/analysis"
	"github.com/umenovrauan/kodama/internal/lap"
	"github.com/umenovrauan/kodama/internal/track"
)

func compare(args []string) error {
	if len(args) != 1 && len(args) != 3 {
		return errors.New("compare: expected a lap file, or a lap file with track and car")
	}
	path := args[0]
	carDir := filepath.Dir(path)
	trackID, car := filepath.Base(filepath.Dir(carDir)), filepath.Base(carDir)
	if len(args) == 3 {
		trackID, car = args[1], args[2]
	}

	t, err := track.Find(trackID)
	if err != nil {
		return err
	}
	tracker, err := analysis.NewTracker(t, car)
	if err != nil {
		return err
	}
	frames, err := lap.ReadFile(path)
	if err != nil {
		return err
	}

	lapTime := lap.Finish(frames).LapTime
	refTime := time.Duration(tracker.ReferenceLap() * float64(time.Second))
	fmt.Printf("lap %s, reference %s, %+.2f s\n\n",
		formatLapTime(lapTime), formatLapTime(refTime), (lapTime - refTime).Seconds())

	for _, f := range frames {
		if result, ok := tracker.Add(f); ok {
			fmt.Println(result)
		}
	}
	if result, ok := tracker.Finish(); ok {
		fmt.Println(result)
	}
	return nil
}
