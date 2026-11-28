package demo

import (
	"fmt"
	"image"
	"image/color"
	"slices"

	osk "github.com/bstkhq/go-ebiten-osk"
	"github.com/bstkhq/go-ebiten-osk/internal/pointerecho"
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
	g.rememberLocaleTouch()
	for _, id := range g.touches {
		if slices.Contains(g.previousTouches, id) {
			continue
		}
		if handled, err := g.selectAt(image.Pt(ebiten.TouchPosition(id)), osk.PointerID(id)); handled {
			return err
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		_, err := g.selectAt(image.Pt(ebiten.CursorPosition()), osk.Mouse)
		return err
	}
	return nil
}

func (g *game) selectAt(point image.Point, id osk.PointerID) (bool, error) {
	if point.In(g.view.locale) {
		return true, g.tapLocale(point, id)
	}
	for index, rect := range g.view.fields {
		if index != g.active && point.In(rect) {
			return true, g.focus(index)
		}
	}
	return false, nil
}

type localeTap struct {
	at   image.Point
	tick int64
	id   osk.PointerID
}

func (g *game) rememberLocaleTouch() {
	last := g.lastLocaleTap
	if last == nil || last.id == osk.Mouse {
		return
	}
	id := ebiten.TouchID(last.id)
	if slices.Contains(g.touches, id) {
		last.at = image.Pt(ebiten.TouchPosition(id))
		last.tick = ebiten.Tick()
	}
}

func (g *game) tapLocale(at image.Point, id osk.PointerID) error {
	tap := &localeTap{at: at, tick: ebiten.Tick(), id: id}
	if last := g.lastLocaleTap; last != nil && last.echoes(tap, g.density) {
		// A touch arriving after a mouse echo owns the tap through its release.
		if id != osk.Mouse {
			g.lastLocaleTap = tap
		}
		return nil
	}
	g.lastLocaleTap = tap
	return g.cycleLocale()
}

func (last localeTap) echoes(tap *localeTap, scale float64) bool {
	return (last.id == osk.Mouse) != (tap.id == osk.Mouse) &&
		tap.tick-last.tick <= pointerecho.RecentTicks &&
		pointerecho.Near(last.at, tap.at, scale)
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
