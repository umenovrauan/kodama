package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/umenovrauan/kodama/internal/lap"
	"github.com/umenovrauan/kodama/internal/telemetry"
	"github.com/umenovrauan/kodama/internal/track"
	"log"
	"os"
	"os/signal"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	r := telemetry.NewReader(60)
	errc := make(chan error, 1)
	go func() { errc <- r.Run(ctx) }()

	rec := lap.NewRecorder("laps")

	fmt.Println("kodama: waiting for ACC... (Ctrl+C to exit)")

	var shown telemetry.Session
	for f := range r.Frames() {
		s, ok := r.Session()
		if !ok {
			continue
		}

		if s != shown {
			fmt.Printf("== %s / %s, maxRPM %d, SM %s\n", s.Track, s.Car, s.MaxRPM, s.SMVersion)
			if t, err := track.Find(s.Track); err != nil {
				log.Println(err)
			} else {
				fmt.Printf("== track: %s, %d corners known\n", t.Name, len(t.Corners))
			}
			shown = s
		}

		path, err := rec.Add(f, s)
		if err != nil {
			log.Println("save lap:", err)
		} else if path != "" {
			fmt.Println("== lap saved:", path)
		}

		fmt.Printf("lap %2d pos %.3f %5.1f km/h gas %.2f brake %.2f steer %+.2f gear %2d %v\n",
			f.Lap, f.TrackPos, f.Speed*3.6, f.Throttle, f.Brake, f.Steer, f.Gear,
			f.LapTime.Round(10*time.Millisecond))
	}

	if err := <-errc; err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
	fmt.Printf("exit, dropped frames: %d\n", r.Dropped())
}
