package demo

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	osk "github.com/bstkhq/go-ebiten-osk"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/tinne26/etxt"
)

var fields = [...]struct {
	label  string
	kind   osk.Kind
	action osk.FieldAction
}{
	{"Name", osk.KindText, osk.ActionNext},
	{"Email", osk.KindEmail, osk.ActionNext},
	{"Number", osk.KindNumber, osk.ActionDone},
}

func (g *game) handlePointer() error {
	g.previousTouches, g.touches = g.touches, ebiten.AppendTouchIDs(g.previousTouches[:0])
	for _, id := range g.touches {
		if slices.Contains(g.previousTouches, id) {
			continue
		}
		if handled, err := g.selectAt(image.Pt(ebiten.TouchPosition(id)), false); handled {
			return err
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		_, err := g.selectAt(image.Pt(ebiten.CursorPosition()), true)
		return err
	}
	return nil
}

func (g *game) selectAt(point image.Point, mouse bool) (bool, error) {
	if point.In(g.view.locale) {
		return true, g.tapLocale(point, mouse)
	}
	for index, rect := range g.view.fields {
		if index != g.active && point.In(rect) {
			return true, g.focus(index)
		}
	}
	return false, nil
}

type localeTap struct {
	at    image.Point
	tick  int64
	mouse bool
}

func (g *game) tapLocale(at image.Point, mouse bool) error {
	tick := ebiten.Tick()
	// A touchscreen can report one landing as both a touch and a mouse click.
	if last := g.lastLocaleTap; last != nil && last.mouse != mouse && tick-last.tick <= 3 {
		delta := at.Sub(last.at)
		if math.Hypot(float64(delta.X), float64(delta.Y)) <= 12*g.density {
			return nil
		}
	}
	g.lastLocaleTap = &localeTap{at: at, tick: tick, mouse: mouse}
	return g.cycleLocale()
}

func (g *game) focus(index int) error {
	form := g.preferredForm
	if fields[index].kind == osk.KindEmail {
		form = osk.Full
	}
	return g.showStock(g.locale, form, index)
}

func (g *game) queueAction(action osk.FieldAction) {
	g.actions = append(g.actions, action)
}

func (g *game) handleActions() error {
	for _, action := range g.actions {
		if err := g.handleAction(action); err != nil {
			return err
		}
	}
	return nil
}

func (g *game) handleAction(action osk.FieldAction) error {
	switch action {
	case osk.ActionNext:
		if g.active+1 < len(fields) {
			return g.focus(g.active + 1)
		}
	case osk.ActionDone:
		g.submissions++
	}
	return nil
}

func (g *game) drawFields(screen *ebiten.Image) {
	g.text.SetAlign(etxt.Left | etxt.VertCenter)
	for index, field := range fields {
		rect := g.view.fields[index]
		g.text.SetSize(14 * g.view.scale)
		g.text.Draw(screen, field.label, rect.Min.X, rect.Min.Y-g.view.px(12))
		fill := color.RGBA{0x31, 0x36, 0x40, 0xff}
		value := string(g.values[index])
		if index == g.active {
			fill = color.RGBA{0x43, 0x51, 0x66, 0xff}
			value += "_"
		}
		screen.SubImage(rect).(*ebiten.Image).Fill(fill)
		padding := g.view.px(8)
		fieldImage := screen.SubImage(rect.Inset(padding)).(*ebiten.Image)
		g.text.SetSize(24 * g.view.scale)
		g.text.Draw(fieldImage, value, rect.Min.X+padding, rect.Min.Y+rect.Dy()/2)
	}
	g.text.SetSize(14 * g.view.scale)
	y := g.view.fields[len(fields)-1].Max.Y + g.view.px(18)
	g.text.Draw(screen, fmt.Sprintf("Local submissions  %d", g.submissions), g.view.px(16), y)
}
