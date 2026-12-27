package overlay

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	windowWidth  = 480
	windowHeight = 300
	avatarHeight = 290
	screenMargin = 16
	panelWidth   = 300
	panelPadding = 14
	breathHeight = 3
)

var (
	panelColor  = color.NRGBA{R: 14, G: 17, B: 22, A: 215}
	titleColor  = color.NRGBA{R: 165, G: 175, B: 188, A: 255}
	textColor   = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	slowerColor = color.NRGBA{R: 255, G: 122, B: 107, A: 255}
	fasterColor = color.NRGBA{R: 111, G: 224, B: 150, A: 255}
)

func (o *Overlay) Update() error {
	if o.ctx.Err() != nil {
		return ebiten.Termination
	}
	if !o.placed {
		o.place()
		o.placed = true
	} else if o.menu == nil {
		o.drag(cursorPosition())
	} else if o.updateMenu(cursorPosition()) {
		return ebiten.Termination
	}

	level, speaking := o.cfg.Voice.Level()
	o.face.update(time.Now(), level, speaking)
	return nil
}

func (o *Overlay) Layout(width, height int) (int, int) {
	scale := ebiten.Monitor().DeviceScaleFactor()
	return int(float64(width) * scale), int(float64(height) * scale)
}

func (o *Overlay) Draw(screen *ebiten.Image) {
	scale := float64(screen.Bounds().Dx()) / windowWidth
	if o.sheet != nil {
		o.drawAvatar(screen, scale)
	}
	if o.menu != nil {
		o.drawMenu(screen, scale)
		return
	}

	panelX := o.avatarWidth()
	if o.right {
		panelX = windowWidth - panelX - panelWidth
	}
	o.drawPanel(screen, max(panelX, 0), scale)
}

func (o *Overlay) drawAvatar(screen *ebiten.Image, scale float64) {
	if o.frames == nil {
		o.frames = cutSheet(o.sheet)
	}
	frame := o.frames[o.face.frame()]
	w, h := float64(frame.Bounds().Dx()), float64(frame.Bounds().Dy())
	breath := breathHeight * (1 + math.Sin(float64(time.Now().UnixMilli())/650)) / 2
	zoom := o.zoom(avatarHeight + breath)
	x := 0.0
	if o.right {
		x = windowWidth - w*zoom
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(zoom*scale, zoom*scale)
	op.GeoM.Translate(x*scale, (windowHeight-h*zoom)*scale)
	screen.DrawImage(frame, op)
}

type line struct {
	text  string
	size  float64
	color color.Color
}

func (o *Overlay) drawPanel(screen *ebiten.Image, x, scale float64) {
	o.mu.Lock()
	hint, result, lostS := o.hint, o.result, o.lostS
	o.mu.Unlock()

	now := time.Now()
	var lines []line
	if now.Before(hint.until) {
		lines = append(lines, line{hint.title, 14, titleColor}, line{hint.text, 22, textColor})
	}
	if now.Before(result.until) {
		lines = append(lines,
			line{result.title, 14, titleColor},
			line{result.text, 22, lostColor(result.text)},
			line{fmt.Sprintf("lap %+.2f s", lostS), 14, titleColor})
	}
	if len(lines) == 0 {
		return
	}

	const lineGap = 1.35
	var wrapped []line
	height := 2.0 * panelPadding
	for _, l := range lines {
		for _, part := range o.wrap(l.text, l.size, panelWidth-2*panelPadding) {
			wrapped = append(wrapped, line{part, l.size, l.color})
			height += l.size * lineGap
		}
	}

	y := windowHeight - height - 20
	vector.FillRect(screen, float32(x*scale), float32(y*scale), float32(panelWidth*scale), float32(height*scale), panelColor, false)
	y += panelPadding
	for _, l := range wrapped {
		op := &text.DrawOptions{}
		op.GeoM.Translate((x+panelPadding)*scale, y*scale)
		op.ColorScale.ScaleWithColor(l.color)
		text.Draw(screen, l.text, &text.GoTextFace{Source: o.font, Size: l.size * scale}, op)
		y += l.size * lineGap
	}
}

func lostColor(value string) color.Color {
	if strings.HasPrefix(value, "-") {
		return fasterColor
	}
	return slowerColor
}

func (o *Overlay) wrap(s string, size, width float64) []string {
	f := &text.GoTextFace{Source: o.font, Size: size}
	var lines []string
	current := ""
	for _, word := range strings.Fields(s) {
		next := strings.TrimSpace(current + " " + word)
		if w, _ := text.Measure(next, f, 0); w > width && current != "" {
			lines = append(lines, current)
			next = word
		}
		current = next
	}
	return append(lines, current)
}

func cutSheet(sheet image.Image) []*ebiten.Image {
	img := ebiten.NewImageFromImage(sheet)
	w, h := img.Bounds().Dx()/sheetColumns, img.Bounds().Dy()/sheetRows
	frames := make([]*ebiten.Image, 0, sheetColumns*sheetRows)
	for row := range sheetRows {
		for column := range sheetColumns {
			cell := image.Rect(column*w, row*h, (column+1)*w, (row+1)*h)
			frame := ebiten.NewImage(w, h)
			frame.DrawImage(img.SubImage(cell).(*ebiten.Image), nil)
			frames = append(frames, frame)
		}
	}
	return frames
}

func cornerPosition(corner string, screenW, screenH int) (x, y int, err error) {
	left, top := screenMargin, screenMargin
	right, bottom := screenW-windowWidth-screenMargin, screenH-windowHeight
	switch corner {
	case "top-left":
		return left, top, nil
	case "top-right":
		return right, top, nil
	case "bottom-left":
		return left, bottom, nil
	case "bottom-right":
		return right, bottom, nil
	default:
		return 0, 0, fmt.Errorf("overlay: unknown corner %q, use top-left, top-right, bottom-left or bottom-right", corner)
	}
}
