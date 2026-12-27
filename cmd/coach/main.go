package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/umenovrauan/kodama/internal/analysis"
	"github.com/umenovrauan/kodama/internal/lap"
	"github.com/umenovrauan/kodama/internal/overlay"
	"github.com/umenovrauan/kodama/internal/persona"
	"github.com/umenovrauan/kodama/internal/telemetry"
	"github.com/umenovrauan/kodama/internal/track"
)

func main() {
	personaName := flag.String("persona", "", "folder name in personas (default: the first one)")
	lang := flag.String("lang", "", "voice language folder (default: the first one)")
	showOverlay := flag.Bool("overlay", true, "show the assistant over the game")
	corner := flag.String("corner", "", "overlay corner: top-left, top-right, bottom-left, bottom-right (default: where you dragged it, or bottom-right)")
	flag.Parse()

	voice, err := persona.NewVoice(*personaName, *lang)
	if err != nil {
		log.Println(err)
		fmt.Println("kodama: running without voice")
	} else {
		fmt.Printf("kodama: persona %s, language %s\n", voice.Persona, voice.Lang)
	}

	var screen *overlay.Overlay
	if *showOverlay {
		screen, err = overlay.New(overlay.Config{
			AvatarPath: persona.AvatarPath(*personaName),
			Corner:     *corner,
			Level:      voice.Level,
		})
		if err != nil {
			log.Fatal(err)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	err = overlay.Run(ctx, stop, screen, func() error { return coach(ctx, voice, screen) })
	if err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}

func coach(ctx context.Context, voice *persona.Voice, screen *overlay.Overlay) error {
	r := telemetry.NewReader(60)
	errc := make(chan error, 1)
	go func() { errc <- r.Run(ctx) }()

	rec := lap.NewRecorder("laps")

	fmt.Println("kodama: waiting for ACC... (Ctrl+C to exit)")

	var shown telemetry.Session
	var tracker *analysis.Tracker
	var advisor *analysis.Advisor
	var bestLapS, lostS float64
	for f := range r.Frames() {
		s, ok := r.Session()
		if !ok {
			continue
		}

		if s != shown {
			fmt.Printf("\r== %s / %s, maxRPM %d, SM %s\n", s.Track, s.Car, s.MaxRPM, s.SMVersion)
			tracker, advisor, bestLapS, lostS = newTracker(s), nil, 0, 0
			if tracker != nil {
				advisor = analysis.NewAdvisor(tracker)
			}
			shown = s
		}

		path, err := rec.Add(f, s)
		if err != nil {
			log.Println("save lap:", err)
		} else if path != "" {
			fmt.Printf("\r%-90s\n", "== lap saved: "+path)
		}

		if tracker != nil {
			if result, ok := tracker.Add(f); ok {
				fmt.Printf("\r%-90s\n", result)
				advisor.Learn(result)
				if result.Index == 0 {
					lostS = 0
				}
				lostS += result.LostS
				screen.ShowResult(result.Corner.Name, result.LostS, lostS)
				if result.LapS > 0 && (bestLapS == 0 || result.LapS < bestLapS) {
					if bestLapS > 0 {
						voice.Say(persona.Praise)
						screen.ShowHint("New best lap", fmt.Sprintf("%.3f s", result.LapS))
					}
					bestLapS = result.LapS
				}
			}
			if hint, ok := advisor.Add(f); ok {
				fmt.Printf("\r%-90s\n", ">> "+hint.String())
				voice.Say(hint.Phrases()...)
				screen.ShowHint(hint.Corner.Name, hint.Text())
			}
		}

		status := fmt.Sprintf("lap %2d pos %.3f %5.1f km/h gas %.2f brake %.2f steer %+.2f gear %2d %v",
			f.Lap, f.TrackPos, f.Speed*3.6, f.Throttle, f.Brake, f.Steer, f.Gear,
			f.LapTime.Round(10*time.Millisecond))
		fmt.Printf("\r%-90s", status)
	}

	fmt.Printf("\nexit, dropped frames: %d\n", r.Dropped())
	return <-errc
}

func newTracker(s telemetry.Session) *analysis.Tracker {
	t, err := track.Find(s.Track)
	if err != nil {
		log.Println(err)
		return nil
	}
	tracker, err := analysis.NewTracker(t, s.Car)
	if err != nil {
		log.Println(err)
		return nil
	}
	fmt.Printf("== %s, reference lap %.3f s\n", t.Name, tracker.ReferenceLap())
	return tracker
}
