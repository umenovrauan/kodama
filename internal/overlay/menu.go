package overlay

import (
	"image"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	menuWidth     = 170
	menuRowHeight = 30
	menuTextSize  = 16
)

var menuHoverColor = color.NRGBA{R: 52, G: 60, B: 72, A: 255}

func (o *Overlay) openMenu() {
	o.menu = append(o.cfg.Voice.Choices(), "exit")
}

func (o *Overlay) updateMenu(cursor image.Point) (exit bool) {
	inside := cursor.In(image.Rect(0, 0, windowWidth, windowHeight))
	if !inside || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		o.menu = nil
		return false
	}
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return false
	}

	items := o.menu
	for i, item := range items {
		if !cursor.In(o.menuRow(i)) {
			continue
		}
		if i == len(items)-1 {
			return true
		}
		if err := o.choose(item); err != nil {
			log.Println(err)
		}
	}
	o.menu = nil
	return false
}

func (o *Overlay) choose(name string) error {
	if err := o.cfg.Voice.Choose(name); err != nil {
		return err
	}
	sheet, err := readSheet(o.cfg.Voice.AvatarPath())
	if err != nil {
		return err
	}
	o.sheet, o.frames = sheet, nil
	return nil
}

func (o *Overlay) rowHeight() int {
	return min(menuRowHeight, (windowHeight-20)/len(o.menu))
}

func (o *Overlay) menuRow(i int) image.Rectangle {
	x := int(o.avatarWidth())
	if o.right {
		x = windowWidth - x - menuWidth
	}
	y := windowHeight - 20 - (len(o.menu)-i)*o.rowHeight()
	return image.Rect(x, y, x+menuWidth, y+o.rowHeight())
}

func (o *Overlay) drawMenu(screen *ebiten.Image, scale float64) {
	cursor := cursorPosition()
	for i, item := range o.menu {
		row := o.menuRow(i)
		background := panelColor
		if cursor.In(row) {
			background = menuHoverColor
		}
		vector.FillRect(screen,
			float32(float64(row.Min.X)*scale), float32(float64(row.Min.Y)*scale),
			float32(menuWidth*scale), float32(float64(o.rowHeight())*scale), background, false)

		textColor := textColor
		if item == o.cfg.Voice.Current() {
			textColor = fasterColor
		}
		op := &text.DrawOptions{}
		op.GeoM.Translate(float64(row.Min.X+panelPadding)*scale, (float64(row.Min.Y)+float64(o.rowHeight()-menuTextSize*5/4)/2)*scale)
		op.ColorScale.ScaleWithColor(textColor)
		text.Draw(screen, item, &text.GoTextFace{Source: o.font, Size: menuTextSize * scale}, op)
	}
}
