package analysis

import (
	"fmt"
	"strings"

	"github.com/umenovrauan/kodama/internal/telemetry"
	"github.com/umenovrauan/kodama/internal/track"
)

const (
	brakePressed = 0.2
	fullThrottle = 0.95
	maxStepBack  = 0.01
)

type section struct {
	corner     track.Corner
	ref        track.Reference
	endM, endS float64
}

type Tracker struct {
	trackID  string
	length   float64
	refLap   float64
	sections []section

	prev    telemetry.Frame
	started bool

	active  bool
	fullLap bool
	current int
	enterS  float64
	result  Result
}

func NewTracker(t track.Track, car string) (*Tracker, error) {
	car = strings.ToLower(car)
	refLap, ok := t.ReferenceLap[car]
	if !ok {
		return nil, fmt.Errorf("analysis: no reference lap for %s / %s", t.ID, car)
	}

	var sections []section
	for _, c := range t.Corners {
		ref, ok := c.Reference[car]
		if !ok {
			return nil, fmt.Errorf("analysis: no reference for corner %q of %s / %s", c.Name, t.ID, car)
		}
		if n := len(sections); n > 0 {
			sections[n-1].endM, sections[n-1].endS = ref.StartM, ref.StartS
		}
		sections = append(sections, section{corner: c, ref: ref, endM: t.Length, endS: refLap})
	}
	return &Tracker{trackID: t.ID, length: t.Length, refLap: refLap, sections: sections}, nil
}

func (t *Tracker) ReferenceLap() float64 { return t.refLap }

func (t *Tracker) Add(f telemetry.Frame) (Result, bool) {
	prev, started := t.prev, t.started
	t.prev, t.started = f, true

	if !started || newLap(prev, f) {
		result, ok := t.finish(prev.LapTime.Seconds())
		t.active, t.fullLap = false, false
		if f.TrackPos < maxStepBack && f.LapTime.Seconds() < 1 {
			t.enter(0, 0)
			t.fullLap = true
			t.observe(prev, f)
		}
		return result, ok
	}

	if f.TrackPos < prev.TrackPos-maxStepBack {
		t.active, t.fullLap = false, false
		return Result{}, false
	}

	var result Result
	var ok bool
	if next, at, crossed := t.crossed(prev, f); crossed {
		if t.active && t.current == next-1 {
			result, ok = t.leave(at), true
		}
		t.enter(next, at)
	}
	if t.active {
		t.observe(prev, f)
	}
	return result, ok
}

func (t *Tracker) Finish() (Result, bool) {
	result, ok := t.finish(t.prev.LapTime.Seconds())
	t.active, t.started = false, false
	return result, ok
}

func newLap(prev, f telemetry.Frame) bool {
	return f.Lap != prev.Lap || f.LapTime < prev.LapTime || prev.TrackPos > 0.9 && f.TrackPos < 0.1
}

func (t *Tracker) crossed(prev, f telemetry.Frame) (next int, at float64, ok bool) {
	from, to := prev.TrackPos*t.length, f.TrackPos*t.length
	for i, s := range t.sections[1:] {
		if from < s.ref.StartM && s.ref.StartM <= to {
			part := (s.ref.StartM - from) / (to - from)
			a, b := prev.LapTime.Seconds(), f.LapTime.Seconds()
			return i + 1, a + part*(b-a), true
		}
	}
	return 0, 0, false
}

func (t *Tracker) enter(i int, at float64) {
	t.active, t.current, t.enterS = true, i, at
	t.result = Result{Index: i, Corner: t.sections[i].corner, Ref: t.sections[i].ref}
}

func (t *Tracker) leave(at float64) Result {
	s := t.sections[t.current]
	t.result.LostS = (at - t.enterS) - (s.endS - s.ref.StartS)
	return t.result
}

func (t *Tracker) finish(at float64) (Result, bool) {
	if !t.active || t.current != len(t.sections)-1 {
		return Result{}, false
	}
	result := t.leave(at)
	if t.fullLap && !t.prev.Invalid {
		result.LapS = at
	}
	return result, true
}

func (t *Tracker) observe(prev, f telemetry.Frame) {
	r := &t.result
	at, kmh := f.TrackPos*t.length, f.Speed*3.6
	if r.MinKmh == 0 || kmh < r.MinKmh {
		r.MinKmh, r.ThrottleM = kmh, 0
	} else if r.ThrottleM == 0 && f.Throttle > fullThrottle {
		r.ThrottleM = at
	}
	if r.BrakeM == 0 && prev.Brake <= brakePressed && f.Brake > brakePressed {
		r.BrakeM = at
	}
}
