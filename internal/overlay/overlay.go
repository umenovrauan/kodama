package overlay

import (
	"bytes"
	"context"
	_ "embed"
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

//go:embed default.png
var defaultAvatar []byte

type Config struct {
	AvatarPath string
	Corner     string // empty: where the avatar was dropped last time
	Level      func() (level float64, speaking bool)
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

	data := defaultAvatar
	if cfg.AvatarPath != "" {
		var err error
		if data, err = os.ReadFile(cfg.AvatarPath); err != nil {
			return nil, fmt.Errorf("overlay: %w", err)
		}
	}
	sheet, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("overlay: read avatar %s: %w", cfg.AvatarPath, err)
	}
	if b := sheet.Bounds(); b.Dx() < sheetColumns || b.Dy() < sheetRows {
		return nil, fmt.Errorf("overlay: avatar %s is too small", cfg.AvatarPath)
	}
	font, err := text.NewGoTextFaceSource(bytes.NewReader(gomedium.TTF))
	if err != nil {
		return nil, fmt.Errorf("overlay: %w", err)
	}
	return &Overlay{cfg: cfg, sheet: sheet, font: font}, nil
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
	ebiten.SetTPS(ebiten.SyncWithFPS) // one cursor reading per update, or dragging shakes
	err := ebiten.RunGameWithOptions(o, &ebiten.RunGameOptions{
		InitUnfocused:     true,
		ScreenTransparent: true,
		SkipTaskbar:       true,
	})
	if err != nil {
		log.Println("overlay:", err)
	}
	return <-done
}
