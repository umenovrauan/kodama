package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/umenovrauan/kodama/internal/lap"
	"github.com/umenovrauan/kodama/internal/telemetry"
	"github.com/umenovrauan/kodama/internal/track"
)

const maxFrameGap = 100 * time.Millisecond

const usage = `usage:
  laps show <file.csv>              print lap summary
  laps play [-speed 1] <file.csv>   replay lap (2 = twice as fast, 0 = no delays)
  laps tracks                       list known tracks
  laps tracks <id>                  print track corners
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}

	var err error
	switch cmd, args := os.Args[1], os.Args[2:]; cmd {
	case "show":
		err = show(args)
	case "play":
		err = play(args)
	case "tracks":
		err = showTracks(args)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", cmd, usage)
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "laps:", err)
		os.Exit(1)
	}
}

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

func play(args []string) error {
	fs := flag.NewFlagSet("play", flag.ExitOnError)
	speed := fs.Float64("speed", 1, "playback speed: 1 = real time, 2 = twice as fast, 0 = no delays")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("play: exactly one file expected, flags go before the file")
	}

	frames, err := lap.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	p := lap.NewReplay(frames, *speed)
	errc := make(chan error, 1)
	go func() { errc <- p.Run(ctx) }()

	for f := range p.Frames() {
		printFrame(f)
	}

	if err := <-errc; err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

func showTracks(args []string) error {
	switch len(args) {
	case 0:
		return listTracks()
	case 1:
		return showTrack(args[0])
	default:
		return errors.New("tracks: at most one track id expected")
	}
}

func listTracks() error {
	tracks, err := track.All()
	if err != nil {
		return err
	}
	for _, t := range tracks {
		fmt.Printf("%-16s %6s m  corners %2d  %s\n", t.ID, orUnknown(t.Length), len(t.Corners), t.Name)
	}
	return nil
}

func showTrack(id string) error {
	t, err := track.Find(id)
	if err != nil {
		return err
	}
	fmt.Printf("%s, %s m\n", t.Name, orUnknown(t.Length))
	for _, c := range t.Corners {
		fmt.Printf("%3s  %-12s %s\n", orUnknown(c.Number), orUnknown(c.Direction), c.Name)
	}
	return nil
}

func orUnknown[T comparable](v T) string {
	var zero T
	if v == zero {
		return "?"
	}
	return fmt.Sprint(v)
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

func printFrame(f telemetry.Frame) {
	fmt.Printf("lap %2d pos %.3f %5.1f km/h gas %.2f brake %.2f steer %+.2f gear %2d %v\n",
		f.Lap, f.TrackPos, f.Speed*3.6, f.Throttle, f.Brake, f.Steer, f.Gear,
		f.LapTime.Round(10*time.Millisecond))
}

func formatLapTime(d time.Duration) string {
	m := d / time.Minute
	s := d % time.Minute / time.Second
	ms := d % time.Second / time.Millisecond
	return fmt.Sprintf("%d:%02d.%03d", m, s, ms)
}
