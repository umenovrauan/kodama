package overlay

import (
	"image"
	"log"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/umenovrauan/kodama/internal/settings"
)

const defaultCorner = "bottom-left"

func (o *Overlay) place() {
	screenW, screenH := ebiten.Monitor().Size()
	if o.cfg.Corner == "" {
		if saved := settings.Load().Avatar; saved != nil {
			o.settle(saved.X, saved.Y, screenW, screenH)
			return
		}
	}
	corner := o.corner()
	o.right = strings.HasSuffix(corner, "right")
	if x, y, err := cornerPosition(corner, screenW, screenH); err == nil {
		ebiten.SetWindowPosition(x, y)
	}
}

func (o *Overlay) corner() string {
	if o.cfg.Corner == "" {
		return defaultCorner
	}
	return o.cfg.Corner
}

func (o *Overlay) settle(avatarX, y, screenW, screenH int) settings.Position {
	avatarW := int(o.avatarWidth())
	avatarX = max(0, min(avatarX, screenW-avatarW))
	y = max(0, min(y, screenH-windowHeight))

	o.right = avatarX+avatarW/2 > screenW/2
	ebiten.SetWindowPosition(avatarX-o.avatarX(), y)
	return settings.Position{X: avatarX, Y: y}
}

func (o *Overlay) drag(cursor image.Point) {
	if !o.dragging {
		over := o.overAvatar(cursor)
		if over == ebiten.IsWindowMousePassthrough() {
			ebiten.SetWindowMousePassthrough(!over)
		}
		if over && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			o.dragging, o.grabbed = true, cursor
		}
		if over && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
			o.openMenu()
		}
		return
	}

	x, y := ebiten.WindowPosition()
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		ebiten.SetWindowPosition(x+cursor.X-o.grabbed.X, y+cursor.Y-o.grabbed.Y)
		return
	}
	o.dragging = false
	screenW, screenH := ebiten.Monitor().Size()
	position := o.settle(x+o.avatarX(), y, screenW, screenH)
	if err := settings.Update(func(s *settings.Settings) { s.Avatar = &position }); err != nil {
		log.Println("overlay: save position:", err)
	}
}

func cursorPosition() image.Point {
	scale := ebiten.Monitor().DeviceScaleFactor()
	x, y := ebiten.CursorPosition()
	return image.Pt(int(float64(x)/scale), int(float64(y)/scale))
}

func (o *Overlay) cellSize() (w, h float64) {
	b := o.sheet.Bounds()
	return float64(b.Dx() / sheetColumns), float64(b.Dy() / sheetRows)
}

func (o *Overlay) zoom(height float64) float64 {
	w, h := o.cellSize()
	return min(height/h, (windowWidth-panelWidth)/w)
}

func (o *Overlay) avatarWidth() float64 {
	if o.sheet == nil {
		return 0
	}
	w, _ := o.cellSize()
	return w * o.zoom(avatarHeight)
}

func (o *Overlay) avatarX() int {
	if o.right {
		return windowWidth - int(o.avatarWidth())
	}
	return 0
}

func (o *Overlay) overAvatar(p image.Point) bool {
	if o.sheet == nil {
		return false
	}
	w, h := o.cellSize()
	zoom := o.zoom(avatarHeight)
	x := int(float64(p.X-o.avatarX()) / zoom)
	y := int((float64(p.Y) - (windowHeight - h*zoom)) / zoom)
	if !image.Pt(x, y).In(image.Rect(0, 0, int(w), int(h))) {
		return false
	}
	b := o.sheet.Bounds()
	_, _, _, alpha := o.sheet.At(b.Min.X+x, b.Min.Y+y).RGBA()
	return alpha > 0x7fff
}
