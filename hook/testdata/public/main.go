// This game runs as an ordinary executable so hook.New sees the linked
// dependency versions in its Go build information.
package main

import (
	"fmt"
	"image"
	"log"

	osk "github.com/bstkhq/go-ebiten-osk"
	"github.com/bstkhq/go-ebiten-osk/hook"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type game struct {
	keyboard *osk.Keyboard
	hook     *hook.Hook
	tick     int
}

func (g *game) AppendPointers(pointers []osk.Pointer) []osk.Pointer {
	if g.tick < 0 {
		for i := range 3 {
			pointers = append(pointers, osk.Pointer{ID: osk.PointerID(10 + i), X: 100 + 200*i, Y: 20, Landed: true})
		}
	} else if g.tick <= 1 {
		pointers = append(pointers, osk.Pointer{ID: 1, X: 20, Y: 20, Landed: g.tick == 0})
	} else if g.tick == 3 {
		pointers = append(pointers, osk.Pointer{ID: 2, X: 20, Y: 20, Landed: true, Lifted: true})
	}
	return pointers
}

func (g *game) Update() error {
	g.keyboard.Update()
	g.hook.Update()

	if g.tick < 0 {
		// Occupy the first three probe candidates so the constructor tests a modifier.
		for _, key := range []ebiten.Key{ebiten.KeyTab, ebiten.KeySpace, ebiten.KeySlash} {
			if !ebiten.IsKeyPressed(key) {
				return fmt.Errorf("startup fixture did not hold %s", key)
			}
		}
		if _, err := hook.New(); err != nil {
			return err
		}
		layout, err := osk.Stock(osk.EnUS, osk.Compact)
		if err != nil {
			return err
		}
		g.tick++
		return g.keyboard.SetLayout(layout)
	}

	const q = ebiten.KeyQ
	type reading struct {
		pressed, down, up bool
		duration          int
		text              string
	}
	want := [...]reading{
		{pressed: true, down: true, duration: 1, text: "Q"},
		{pressed: true, duration: 2},
		{up: true},
		{pressed: true, down: true, up: true, text: "Q"},
		{},
	}
	got := reading{ebiten.IsKeyPressed(q), inpututil.IsKeyJustPressed(q), inpututil.IsKeyJustReleased(q),
		inpututil.KeyPressDuration(q), string(ebiten.AppendInputChars(nil))}
	if got != want[g.tick] {
		return fmt.Errorf("engine tick %d: got %+v, want %+v", g.tick, got, want[g.tick])
	}
	copy := reading{osk.IsKeyPressed(q), osk.IsKeyJustPressed(q), osk.IsKeyJustReleased(q),
		osk.KeyPressDuration(q), string(osk.AppendInputChars(nil))}
	if copy != got {
		return fmt.Errorf("input copy tick %d: got %+v, engine %+v", g.tick, copy, got)
	}
	g.tick++
	if g.tick == len(want) {
		return ebiten.Termination
	}
	return nil
}

func (*game) Draw(*ebiten.Image)         {}
func (*game) Layout(int, int) (int, int) { return 640, 360 }

func run() error {
	h, err := hook.New()
	if err != nil {
		return err
	}
	layout := osk.Layout{
		Positions: osk.Positions{'\t': ebiten.KeyTab, ' ': ebiten.KeySpace, '/': ebiten.KeySlash},
		Layers: []osk.Layer{{Rows: [][]osk.Key{{
			{Do: osk.Type("\t"), Label: "Tab"}, {Do: osk.Type(" ")}, {Do: osk.Type("/")},
		}}}},
	}
	g := &game{hook: h, tick: -1}
	g.keyboard, err = osk.New(layout, h.Option(), osk.WithPointers(g))
	if err != nil {
		return err
	}
	g.keyboard.SetRect(image.Rect(0, 0, 640, 360))
	return ebiten.RunGame(g)
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
