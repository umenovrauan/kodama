package overlay

import (
	"math/rand/v2"
	"time"
)

const (
	frameEyesOpen = iota
	frameEyesHalf
	frameEyesClosed
	_
	frameMouthClosed
	frameMouthSlightly
	frameMouthOpen
	frameMouthRound
)

const (
	blinkStep = 60 * time.Millisecond
	mouthStep = 80 * time.Millisecond
	vowelStep = 240 * time.Millisecond

	quietLevel = 0.15
	loudLevel  = 0.5
)

var blinkFrames = []int{frameEyesHalf, frameEyesClosed, frameEyesHalf}

type face struct {
	current    int
	nextBlink  time.Time
	mouthUntil time.Time
}

func (f *face) frame() int { return f.current }

func (f *face) update(now time.Time, level float64, speaking bool) {
	if speaking {
		if now.After(f.mouthUntil) {
			f.current, f.mouthUntil = mouthFrame(now, level), now.Add(mouthStep)
		}
		return
	}

	if f.nextBlink.IsZero() {
		f.nextBlink = now.Add(blinkPause())
	}
	f.current = frameEyesOpen
	if since := now.Sub(f.nextBlink); since >= 0 {
		step := int(since / blinkStep)
		if step >= len(blinkFrames) {
			f.nextBlink = now.Add(blinkPause())
			return
		}
		f.current = blinkFrames[step]
	}
}

func mouthFrame(now time.Time, level float64) int {
	switch {
	case level < quietLevel:
		return frameMouthClosed
	case level < loudLevel:
		return frameMouthSlightly
	case now.UnixMilli()/vowelStep.Milliseconds()%3 == 0:
		return frameMouthRound
	default:
		return frameMouthOpen
	}
}

func blinkPause() time.Duration {
	return 2500*time.Millisecond + rand.N(3500*time.Millisecond)
}
