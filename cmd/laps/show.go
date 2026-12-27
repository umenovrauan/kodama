package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/umenovrauan/kodama/internal/lap"
	"github.com/umenovrauan/kodama/internal/telemetry"
)

const maxFrameGap = 100 * time.Millisecond

func show(args []string) error {
	if len(args) != 1 {
		return errors.New("show: exactly one file expected")
	}
	frames, err := lap.ReadFile(args[0])
	if err != nil {
		return err
	}
	if len(frames) < 2 {
		return errors.New("show: not enough frames in file")
	}

	first, last := frames[0], frames[len(frames)-1]
	finish := lap.Finish(frames)
	slowest, fastest := first, first
	minGear, maxGear := first.Gear, first.Gear
	backJumps, gaps := 0, 0
	var longestGap time.Duration

	for i, f := range frames[1:] {
		prev := frames[i]

		minGear, maxGear = min(minGear, f.Gear), max(maxGear, f.Gear)
		if f.Speed < slowest.Speed {
			slowest = f
		}
		if f.Speed > fastest.Speed {
			fastest = f
		}

		wrap := prev.TrackPos > 0.9 && f.TrackPos < 0.1
		if f.TrackPos < prev.TrackPos-0.01 && !wrap {
			backJumps++
		}
		if gap := f.At.Sub(prev.At); gap > maxFrameGap {
			gaps++
			longestGap = max(longestGap, gap)
		}
	}

	duration := last.At.Sub(first.At)
	rate := float64(len(frames)-1) / duration.Seconds()

	fmt.Printf("file:      %s\n", args[0])
	fmt.Printf("lap:       %d\n", first.Lap)
	fmt.Printf("lap time:  %s\n", formatLapTime(finish.LapTime))
	fmt.Printf("recorded:  %s, %d frames (%.1f Hz)\n", formatLapTime(duration), len(frames), rate)
	fmt.Printf("position:  %.3f -> %.3f\n", first.TrackPos, last.TrackPos)
	fmt.Printf("min speed: %.0f km/h at pos %.3f\n", slowest.Speed*3.6, slowest.TrackPos)
	fmt.Printf("max speed: %.0f km/h at pos %.3f\n", fastest.Speed*3.6, fastest.TrackPos)
	fmt.Printf("gears:     %d..%d\n", minGear, maxGear)

	if finish.TyreTemp != (telemetry.Wheels{}) {
		fmt.Printf("setup:     TC %d, TC cut %d, ABS %d, brake bias %.4f, fuel %.1f\n",
			finish.TCLevel, finish.TCCut, finish.ABSLevel, finish.BrakeBias, finish.Fuel)
		fmt.Printf("weather:   air %.1f, road %.1f\n", finish.AirTemp, finish.RoadTemp)
		fmt.Println("average per wheel:")
		printWheels("tyre temp", frames, func(f telemetry.Frame) telemetry.Wheels { return f.TyreTemp })
		printWheels("tyre pressure", frames, func(f telemetry.Frame) telemetry.Wheels { return f.TyrePressure })
		printWheels("brake temp", frames, func(f telemetry.Frame) telemetry.Wheels { return f.BrakeTemp })
	}

	if finish.Invalid {
		fmt.Println("warning: lap is invalid")
	}
	if backJumps > 0 {
		fmt.Printf("warning: position jumped back %d times (teleport or restart?)\n", backJumps)
	}
	if gaps > 0 {
		fmt.Printf("warning: %d gaps longer than %v, longest %v (pause?)\n", gaps, maxFrameGap, longestGap)
	}
	return nil
}

func printWheels(name string, frames []telemetry.Frame, value func(telemetry.Frame) telemetry.Wheels) {
	var sum telemetry.Wheels
	for _, f := range frames {
		for i, v := range value(f) {
			sum[i] += v
		}
	}
	n := float64(len(frames))
	fmt.Printf("  %-14s FL %6.1f  FR %6.1f  RL %6.1f  RR %6.1f\n", name,
		sum[telemetry.FrontLeft]/n, sum[telemetry.FrontRight]/n,
		sum[telemetry.RearLeft]/n, sum[telemetry.RearRight]/n)
}
