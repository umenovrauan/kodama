package main

import (
	"fmt"
	"os"
	"time"
)

const usage = `usage:
  laps show <file.csv>              print lap summary
  laps play [-speed 1] <file.csv>   replay lap (2 = twice as fast, 0 = no delays)
  laps play -voice ru -overlay <file.csv> [<track> <car>]
                                    replay lap with voice hints and the assistant
  laps compare <file.csv>           compare lap with the reference, corner by corner
  laps compare <file.csv> <track> <car>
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
	case "compare":
		err = compare(args)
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

func formatLapTime(d time.Duration) string {
	m := d / time.Minute
	s := d % time.Minute / time.Second
	ms := d % time.Second / time.Millisecond
	return fmt.Sprintf("%d:%02d.%03d", m, s, ms)
}
