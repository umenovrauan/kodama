package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/umenovrauan/kodama/internal/analysis"
	"github.com/umenovrauan/kodama/internal/lap"
	"github.com/umenovrauan/kodama/internal/persona"
	"github.com/umenovrauan/kodama/internal/telemetry"
)

func play(args []string) error {
	fs := flag.NewFlagSet("play", flag.ExitOnError)
	speed := fs.Float64("speed", 1, "playback speed: 1 = real time, 2 = twice as fast, 0 = no delays")
	lang := fs.String("voice", "", "say hints in this language, e.g. ru")
	personaName := fs.String("persona", "", "folder name in personas (default: the first one)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *lang != "" {
		return playWithVoice(fs.Args(), *speed, *personaName, *lang)
	}
	if fs.NArg() != 1 {
		return errors.New("play: exactly one file expected, flags go before the file")
	}

	frames, err := lap.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}

	return replay(frames, *speed, printFrame)
}

func playWithVoice(args []string, speed float64, personaName, lang string) error {
	tracker, err := loadTracker(args)
	if err != nil {
		return err
	}
	frames, err := lap.ReadFile(args[0])
	if err != nil {
		return err
	}
	voice, err := persona.NewVoice(personaName, lang)
	if err != nil {
		return err
	}

	advisor := analysis.NewAdvisor(tracker)
	for _, f := range frames {
		if result, ok := tracker.Add(f); ok {
			advisor.Learn(result)
		}
	}
	if result, ok := tracker.Finish(); ok {
		advisor.Learn(result)
	}

	return replay(frames, speed, func(f telemetry.Frame) {
		if hint, ok := advisor.Add(f); ok {
			fmt.Printf("%s  %s\n", formatLapTime(f.LapTime), hint)
			voice.Say(hint.Phrases()...)
		}
	})
}

func replay(frames []telemetry.Frame, speed float64, show func(telemetry.Frame)) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	p := lap.NewReplay(frames, speed)
	errc := make(chan error, 1)
	go func() { errc <- p.Run(ctx) }()

	for f := range p.Frames() {
		show(f)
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
