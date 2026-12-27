package analysis

import (
	"fmt"

	"github.com/umenovrauan/kodama/internal/telemetry"
	"github.com/umenovrauan/kodama/internal/track"
)

type Advice string

const (
	BrakeLater      Advice = "brake_later"
	BrakeEarlier    Advice = "brake_earlier"
	MoreSpeed       Advice = "more_speed"
	EarlierThrottle Advice = "earlier_throttle"
)

const (
	hintLeadS      = 4.0
	minLostS       = 0.1
	noticeableM    = 25.0
	noticeableKmh  = 8.0
	noticeableRate = 1.0
)

type Hint struct {
	TrackID string
	Corner  track.Corner
	Ref     track.Reference
	Advice  Advice
}

func (h Hint) Phrases() []string {
	return []string{h.TrackID + "_" + h.Corner.Number, string(h.Advice)}
}

func (h Hint) String() string {
	switch h.Advice {
	case BrakeLater:
		return h.Corner.Name + ": brake later"
	case BrakeEarlier:
		return h.Corner.Name + ": brake earlier"
	case MoreSpeed:
		return fmt.Sprintf("%s: carry more speed, %.0f km/h", h.Corner.Name, h.Ref.MinKmh)
	case EarlierThrottle:
		return h.Corner.Name + ": full throttle earlier"
	default:
		return ""
	}
}

type Advisor struct {
	trackID  string
	length   float64
	sections []section
	last     []*Result
	passed   []bool
	prev     telemetry.Frame
}

func NewAdvisor(t *Tracker) *Advisor {
	return &Advisor{
		trackID:  t.trackID,
		length:   t.length,
		sections: t.sections,
		last:     make([]*Result, len(t.sections)),
		passed:   make([]bool, len(t.sections)),
	}
}

func (a *Advisor) Learn(r Result) {
	a.last[r.Index] = &r
}

func (a *Advisor) Add(f telemetry.Frame) (Hint, bool) {
	if f.Lap != a.prev.Lap || f.TrackPos < a.prev.TrackPos-maxStepBack {
		clear(a.passed)
	}
	a.prev = f

	for i, s := range a.sections {
		distance := s.ref.BrakeM - f.TrackPos*a.length
		if s.ref.BrakeM == 0 || a.passed[i] || distance > f.Speed*hintLeadS {
			continue
		}
		a.passed[i] = true
		if distance <= 0 || a.last[i] == nil {
			continue
		}
		if advice, ok := advise(*a.last[i]); ok {
			return Hint{TrackID: a.trackID, Corner: s.corner, Ref: s.ref, Advice: advice}, true
		}
	}
	return Hint{}, false
}

func advise(r Result) (Advice, bool) {
	if r.LostS < minLostS {
		return "", false
	}

	var best Advice
	bestRate := noticeableRate
	consider := func(advice Advice, rate float64) {
		if rate >= bestRate {
			best, bestRate = advice, rate
		}
	}
	if r.BrakeM > 0 {
		consider(BrakeLater, (r.Ref.BrakeM-r.BrakeM)/noticeableM)
		consider(BrakeEarlier, (r.BrakeM-r.Ref.BrakeM)/noticeableM)
	}
	if r.Ref.ThrottleM > 0 && r.ThrottleM > 0 {
		consider(EarlierThrottle, (r.ThrottleM-r.Ref.ThrottleM)/noticeableM)
	}
	consider(MoreSpeed, (r.Ref.MinKmh-r.MinKmh)/noticeableKmh)
	return best, best != ""
}
