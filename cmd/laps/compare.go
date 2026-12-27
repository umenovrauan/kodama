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
	tracker, err := loadTracker(args)
	if err != nil {
		return err
	}
	frames, err := lap.ReadFile(args[0])
	if err != nil {
		return err
	}

	lapTime := lap.Finish(frames).LapTime
	refTime := time.Duration(tracker.ReferenceLap() * float64(time.Second))
	fmt.Printf("lap %s, reference %s, %+.2f s\n\n",
		formatLapTime(lapTime), formatLapTime(refTime), (lapTime - refTime).Seconds())

	advisor := analysis.NewAdvisor(tracker)
	for _, f := range frames {
		if result, ok := tracker.Add(f); ok {
			fmt.Println(result)
			advisor.Learn(result)
		}
	}
	if result, ok := tracker.Finish(); ok {
		fmt.Println(result)
		advisor.Learn(result)
	}

	fmt.Println("\nhints for the next lap:")
	for _, f := range frames {
		if hint, ok := advisor.Add(f); ok {
			fmt.Printf("%s  %s\n", formatLapTime(f.LapTime), hint)
		}
	}
	return nil
}

func loadTracker(args []string) (*analysis.Tracker, error) {
	if len(args) != 1 && len(args) != 3 {
		return nil, errors.New("expected a lap file, or a lap file with track and car")
	}
	carDir := filepath.Dir(args[0])
	trackID, car := filepath.Base(filepath.Dir(carDir)), filepath.Base(carDir)
	if len(args) == 3 {
		trackID, car = args[1], args[2]
	}
	t, err := track.Find(trackID)
	if err != nil {
		return nil, err
	}
	return analysis.NewTracker(t, car)
}
