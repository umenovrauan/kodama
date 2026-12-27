package audio

import (
	"log"
	"sync"
	"time"
)

type Player struct {
	queue chan []string

	mu      sync.Mutex
	playing bool
	env     envelope
	started time.Time
}

func NewPlayer() *Player {
	p := &Player{queue: make(chan []string)}
	go p.run()
	return p
}

func (p *Player) Play(files ...string) bool {
	select {
	case p.queue <- files:
		return true
	default:
		return false
	}
}

func (p *Player) Level() (level float64, playing bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.playing {
		return 0, false
	}
	return p.env.at(time.Since(p.started)), true
}

func (p *Player) run() {
	for files := range p.queue {
		for _, file := range files {
			env, err := readEnvelope(file)
			if err != nil {
				log.Println(err)
				continue
			}
			p.setPlaying(true, env)
			if err := playFile(file); err != nil {
				log.Println(err)
			}
		}
		p.setPlaying(false, nil)
	}
}

func (p *Player) setPlaying(playing bool, env envelope) {
	p.mu.Lock()
	p.playing, p.env, p.started = playing, env, time.Now()
	p.mu.Unlock()
}
