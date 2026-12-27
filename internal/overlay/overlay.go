package overlay

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/png"
	"log"
	"os"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gomedium"
)

const (
	sheetColumns = 4
	sheetRows    = 2

	hintTime   = 5 * time.Second
	resultTime = 8 * time.Second
)

type Config struct {
	Corner string
	Voice  Voice
}

type Voice interface {
	Level() (level float64, speaking bool)
	AvatarPath() string
	Current() string
	Choices() []string
	Choose(name string) error
}

type Overlay struct {
	cfg    Config
	sheet  image.Image
	frames []*ebiten.Image
	font   *text.GoTextFaceSource
	face   face
	ctx    context.Context
	placed bool

	right    bool
	dragging bool
	grabbed  image.Point
	menu     []string

	mu     sync.Mutex
	hint   message
	result message
	lostS  float64
}

type message struct {
	title, text string
	until       time.Time
}

func New(cfg Config) (*Overlay, error) {
	if cfg.Corner != "" {
		if _, _, err := cornerPosition(cfg.Corner, 0, 0); err != nil {
			return nil, err
		}
	}

	sheet, err := readSheet(cfg.Voice.AvatarPath())
	if err != nil {
		return nil, err
	}
	font, err := text.NewGoTextFaceSource(bytes.NewReader(gomedium.TTF))
	if err != nil {
		return nil, fmt.Errorf("overlay: %w", err)
	}
	return &Overlay{cfg: cfg, sheet: sheet, font: font}, nil
}

func readSheet(path string) (image.Image, error) {
	if path == "" {
		return nil, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("overlay: %w", err)
	}
	defer file.Close()

	sheet, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("overlay: read avatar %s: %w", path, err)
	}
	if b := sheet.Bounds(); b.Dx() < sheetColumns || b.Dy() < sheetRows {
		return nil, fmt.Errorf("overlay: avatar %s is too small", path)
	}
	return sheet, nil
}

func (o *Overlay) ShowHint(title, text string) {
	if o == nil {
		return
	}
	o.mu.Lock()
	o.hint = message{title: title, text: text, until: time.Now().Add(hintTime)}
	o.mu.Unlock()
}

func (o *Overlay) ShowResult(corner string, lostS, totalS float64) {
	if o == nil {
		return
	}
	o.mu.Lock()
	o.result = message{title: corner, text: fmt.Sprintf("%+.2f s", lostS), until: time.Now().Add(resultTime)}
	o.lostS = totalS
	o.mu.Unlock()
}

func Run(ctx context.Context, stop context.CancelFunc, o *Overlay, work func() error) error {
	if o == nil {
		return work()
	}
	done := make(chan error, 1)
	go func() {
		done <- work()
		stop()
	}()

	o.ctx = ctx
	ebiten.SetWindowTitle("kodama")
	ebiten.SetWindowSize(windowWidth, windowHeight)
	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowFloating(true)
	ebiten.SetWindowMousePassthrough(true)
	ebiten.SetRunnableOnUnfocused(true)
	ebiten.SetTPS(ebiten.SyncWithFPS)
	err := ebiten.RunGameWithOptions(o, &ebiten.RunGameOptions{
		InitUnfocused:     true,
		ScreenTransparent: true,
	})
	if err != nil {
		log.Println("overlay:", err)
	} else {
		stop()
	}
	return <-done
}
