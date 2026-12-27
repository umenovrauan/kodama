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
	"github.com/umenovrauan/kodama/internal/overlay"
	"github.com/umenovrauan/kodama/internal/persona"
	"github.com/umenovrauan/kodama/internal/telemetry"
)

func play(args []string) error {
	fs := flag.NewFlagSet("play", flag.ExitOnError)
	speed := fs.Float64("speed", 1, "playback speed: 1 = real time, 2 = twice as fast, 0 = no delays")
	lang := fs.String("voice", "", "say hints in this language, e.g. ru")
	personaName := fs.String("persona", "", "folder name in personas (default: the first one)")
	showOverlay := fs.Bool("overlay", false, "show the assistant")
	corner := fs.String("corner", "", "overlay corner: top-left, top-right, bottom-left, bottom-right (default: where you dragged it, or bottom-right)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if *lang != "" || *showOverlay {
		return playWithHints(ctx, stop, fs.Args(), hintOptions{
			speed:   *speed,
			persona: *personaName,
			lang:    *lang,
			overlay: *showOverlay,
			corner:  *corner,
		})
	}
	if fs.NArg() != 1 {
		return errors.New("play: exactly one file expected, flags go before the file")
	}

	frames, err := lap.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}

	return replay(ctx, frames, *speed, printFrame)
}

type hintOptions struct {
	speed   float64
	persona string
	lang    string
	overlay bool
	corner  string
}

func playWithHints(ctx context.Context, stop context.CancelFunc, args []string, opts hintOptions) error {
	tracker, err := loadTracker(args)
	if err != nil {
		return err
	}
	frames, err := lap.ReadFile(args[0])
	if err != nil {
		return err
	}

	var voice *persona.Voice
	if opts.lang != "" {
		if voice, err = persona.NewVoice(opts.persona, opts.lang); err != nil {
			return err
		}
	}
	var screen *overlay.Overlay
	if opts.overlay {
		screen, err = overlay.New(overlay.Config{
			AvatarPath: persona.AvatarPath(opts.persona),
			Corner:     opts.corner,
			Level:      voice.Level,
		})
		if err != nil {
			return err
		}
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

	lostS := 0.0
	show := func(f telemetry.Frame) {
		if result, ok := tracker.Add(f); ok {
			lostS += result.LostS
			screen.ShowResult(result.Corner.Name, result.LostS, lostS)
		}
		if hint, ok := advisor.Add(f); ok {
			fmt.Printf("%s  %s\n", formatLapTime(f.LapTime), hint)
			voice.Say(hint.Phrases()...)
			screen.ShowHint(hint.Corner.Name, hint.Text())
		}
	}
	return overlay.Run(ctx, stop, screen, func() error {
		return replay(ctx, frames, opts.speed, show)
	})
}

func replay(ctx context.Context, frames []telemetry.Frame, speed float64, show func(telemetry.Frame)) error {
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
