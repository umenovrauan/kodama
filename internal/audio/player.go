package audio

import "log"

type Player struct {
	queue chan []string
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

func (p *Player) run() {
	for files := range p.queue {
		for _, file := range files {
			if err := playFile(file); err != nil {
				log.Println(err)
			}
		}
	}
}
