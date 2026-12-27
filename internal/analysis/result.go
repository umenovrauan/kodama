package analysis

import (
	"fmt"
	"math"

	"github.com/umenovrauan/kodama/internal/track"
)

const sameSpotM = 5

type Result struct {
	Index     int
	Corner    track.Corner
	Ref       track.Reference
	LostS     float64
	BrakeM    float64
	MinKmh    float64
	ThrottleM float64
	LapS      float64
}

func (r Result) String() string {
	s := fmt.Sprintf("%-34s %+5.2f s  min %3.0f (ref %3.0f)", r.Corner.Name, r.LostS, r.MinKmh, r.Ref.MinKmh)
	if r.Ref.BrakeM > 0 {
		s += "  brake " + compareSpot(r.BrakeM, r.Ref.BrakeM)
	}
	if r.Ref.ThrottleM > 0 && r.ThrottleM > 0 {
		s += "  throttle " + compareSpot(r.ThrottleM, r.Ref.ThrottleM)
	}
	return s
}

func compareSpot(player, ref float64) string {
	switch diff := player - ref; {
	case player == 0:
		return "none"
	case math.Abs(diff) < sameSpotM:
		return "ok"
	case diff < 0:
		return fmt.Sprintf("%.0f m early", -diff)
	default:
		return fmt.Sprintf("%.0f m late", diff)
	}
}
