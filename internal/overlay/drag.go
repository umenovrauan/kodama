package overlay

import (
	"encoding/json"
	"image"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const defaultCorner = "bottom-right"

// savedPosition is where the avatar was dropped: its left side and the top of the window.
type savedPosition struct {
	X int `json:"x"`
	Y int `json:"y"`
}

func (o *Overlay) place() {
	screenW, screenH := ebiten.Monitor().Size()
	if o.cfg.Corner == "" {
		if saved, ok := loadPosition(); ok {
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

// settle keeps the avatar on the screen and turns the text panel towards its middle.
func (o *Overlay) settle(avatarX, y, screenW, screenH int) savedPosition {
	avatarW := int(o.avatarWidth())
	avatarX = max(0, min(avatarX, screenW-avatarW))
	y = max(0, min(y, screenH-windowHeight))

	o.right = avatarX+avatarW/2 > screenW/2
	ebiten.SetWindowPosition(avatarX-o.avatarX(), y)
	return savedPosition{X: avatarX, Y: y}
}

// drag moves the window while the avatar is held with the left button. Clicks outside
// the avatar go to the game.
func (o *Overlay) drag() {
	scale := ebiten.Monitor().DeviceScaleFactor()
	cursorX, cursorY := ebiten.CursorPosition()
	cursor := image.Pt(int(float64(cursorX)/scale), int(float64(cursorY)/scale))

	if !o.dragging {
		over := o.overAvatar(cursor)
		if over == ebiten.IsWindowMousePassthrough() {
			ebiten.SetWindowMousePassthrough(!over)
		}
		if over && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			o.dragging, o.grabbed = true, cursor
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
	if err := savePosition(o.settle(x+o.avatarX(), y, screenW, screenH)); err != nil {
		log.Println("overlay: save position:", err)
	}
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
	w, _ := o.cellSize()
	return w * o.zoom(avatarHeight)
}

// avatarX is the left side of the avatar inside the window.
func (o *Overlay) avatarX() int {
	if o.right {
		return windowWidth - int(o.avatarWidth())
	}
	return 0
}

// overAvatar looks at the first cell: the silhouette is the same in all of them.
func (o *Overlay) overAvatar(p image.Point) bool {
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

func positionFile() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "kodama", "overlay.json"), nil
}

func loadPosition() (savedPosition, bool) {
	var p savedPosition
	path, err := positionFile()
	if err != nil {
		return p, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return p, false
	}
	if err := json.Unmarshal(data, &p); err != nil {
		log.Printf("overlay: %s: %v", path, err)
		return p, false
	}
	return p, true
}

func savePosition(p savedPosition) error {
	path, err := positionFile()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
