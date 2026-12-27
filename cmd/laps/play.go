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
)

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

func printFrame(f telemetry.Frame) {
	fmt.Printf("lap %2d pos %.3f %5.1f km/h gas %.2f brake %.2f steer %+.2f gear %2d %v\n",
		f.Lap, f.TrackPos, f.Speed*3.6, f.Throttle, f.Brake, f.Steer, f.Gear,
		f.LapTime.Round(10*time.Millisecond))
}
