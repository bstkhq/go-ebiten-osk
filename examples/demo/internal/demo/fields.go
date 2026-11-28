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
	tick := ebiten.Tick()
	for _, id := range g.touches {
		g.recentTouches.Record(tick, image.Pt(ebiten.TouchPosition(id)), true)
	}
	for _, id := range g.touches {
		if slices.Contains(g.previousTouches, id) {
			continue
		}
		at := image.Pt(ebiten.TouchPosition(id))
		if g.mouseTap.echoes(tick, at, g.density) {
			g.mouseTap = nil
			continue
		}
		if handled, err := g.selectAt(at); handled {
			return err
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		at := image.Pt(ebiten.CursorPosition())
		if _, matched := g.recentTouches.Match(tick, at, g.density); matched {
			return nil
		}
		g.mouseTap = &mouseTap{at: at, tick: tick}
		_, err := g.selectAt(at)
		return err
	}
	return nil
}

func (g *game) selectAt(point image.Point) (bool, error) {
	if point.In(g.view.locale) {
		return true, g.cycleLocale()
	}
	for index, rect := range g.view.fields {
		if index != g.active && point.In(rect) {
			return true, g.focus(index)
		}
	}
	return false, nil
}

type mouseTap struct {
	at   image.Point
	tick int64
}

func (tap *mouseTap) echoes(tick int64, at image.Point, scale float64) bool {
	return tap != nil && tick-tap.tick <= pointerecho.RecentTicks && pointerecho.Near(at, tap.at, scale)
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
