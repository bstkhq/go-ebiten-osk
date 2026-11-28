package demo

import (
	"slices"
	"testing"

	ebitenmcp "github.com/bstkhq/go-ebiten-mcp"
	osk "github.com/bstkhq/go-ebiten-osk"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestTheExampleCyclesLocalesAndWrapsOncePerPress(t *testing.T) {
	d := ebitenmcp.T(t)
	d.Click(width/2, boardTop/2)
	d.Type("name")
	locales := osk.StockLocales()
	start := slices.Index(locales, osk.EnUS)
	for _, form := range []osk.Form{osk.Full, osk.Compact} {
		if form == osk.Compact {
			d.Tap(ebiten.KeyF3)
		}
		for step := 1; step <= len(locales); step++ {
			locale := locales[(start+step)%len(locales)]
			d.Hold(4, ebiten.KeyF1)
			d.WithGame(func(ebitenGame ebiten.Game) {
				g := ebitenGame.(*game)
				if g.active != 1 || string(g.values[1]) != "name" {
					t.Errorf("locale switch left field %d active and email text %q", g.active, g.values[1])
				}
				checkVisibleStockLayout(t, g, locale, form, osk.KindEmail, osk.ActionNext)
			})
		}
	}
}

func TestTheExampleSwitchesLocaleAndFormOnTheNumberPad(t *testing.T) {
	d := ebitenmcp.T(t)
	d.Click(width*5/6, boardTop/2)
	d.Click(width/6, boardTop+37) // 1 in Number
	d.Tap(ebiten.KeyF1)
	d.WithGame(func(ebitenGame ebiten.Game) {
		checkVisibleStockLayout(t, ebitenGame.(*game), osk.EsES, osk.Compact, osk.KindNumber, osk.ActionDone)
	})
	d.Click(width/2, boardTop+37) // 2 in Number
	d.Tap(ebiten.KeyF3)
	d.Click(width*5/6, boardTop+37) // 3 in Number
	d.WithGame(func(ebitenGame ebiten.Game) {
		g := ebitenGame.(*game)
		if g.active != 2 || string(g.values[2]) != "123" {
			t.Errorf("layout switches left field %d active and number text %q", g.active, g.values[2])
		}
	})

	d.Click(width/6, boardTop/2) // Name uses the selected form.
	d.WithGame(func(ebitenGame ebiten.Game) {
		checkVisibleStockLayout(t, ebitenGame.(*game), osk.EsES, osk.Full, osk.KindText, osk.ActionNext)
	})
}

func TestTheExampleSwitchesLocaleWithMouseAndTouch(t *testing.T) {
	d := ebitenmcp.T(t)
	start := slices.Index(stockLocales, osk.EnUS)
	d.Click(width-80, 40)
	d.WithGame(func(ebitenGame ebiten.Game) {
		checkVisibleStockLayout(t, ebitenGame.(*game), stockLocales[(start+1)%len(stockLocales)], osk.Compact, osk.KindText, osk.ActionNext)
	})
	d.Tick(4)

	inject := d.Runtime().Injector()
	inject.SetTouches([]ebitenmcp.Touch{{ID: 1, X: width - 80, Y: 40}})
	d.Tick(4)
	inject.SetTouches(nil)
	d.Tick(1)
	d.WithGame(func(ebitenGame ebiten.Game) {
		checkVisibleStockLayout(t, ebitenGame.(*game), stockLocales[(start+2)%len(stockLocales)], osk.Compact, osk.KindText, osk.ActionNext)
	})
}

func TestTheExampleSwitchesLocaleOnceWhenTouchHasAMouseEcho(t *testing.T) {
	for _, scenario := range []struct {
		name       string
		mouseFirst bool
		onRelease  bool
	}{
		{name: "touch first"},
		{name: "mouse first", mouseFirst: true},
		{name: "mouse click after touch release", onRelease: true},
		{name: "mouse clicks at touch start and release", mouseFirst: true, onRelease: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			d := ebitenmcp.T(t)
			start := slices.Index(stockLocales, osk.EnUS)
			inject := d.Runtime().Injector()
			d.Move(width-80, 40)
			touch := func() { inject.SetTouches([]ebitenmcp.Touch{{ID: 1, X: width - 80, Y: 40}}) }
			mouse := func() { inject.MouseDown(ebiten.MouseButtonLeft) }
			if scenario.mouseFirst {
				mouse()
				d.Tick(1)
				touch()
			} else {
				touch()
				d.Tick(1)
				if !scenario.onRelease {
					mouse()
				}
			}
			if scenario.onRelease {
				inject.MouseUp(ebiten.MouseButtonLeft)
				d.Tick(8)
				inject.SetTouches(nil)
				mouse()
			}
			d.Tick(2)
			inject.SetTouches(nil)
			inject.MouseUp(ebiten.MouseButtonLeft)
			d.Tick(1)
			d.WithGame(func(ebitenGame ebiten.Game) {
				g := ebitenGame.(*game)
				if want := stockLocales[(start+1)%len(stockLocales)]; g.locale != want {
					t.Errorf("locale after the touch and mouse echo = %s, want %s", g.locale, want)
				}
			})
		})
	}
}

func TestLocaleReleaseEchoWithAReusedTouchID(t *testing.T) {
	d := ebitenmcp.T(t)
	inject := d.Runtime().Injector()
	d.Move(width-80, 40)
	inject.SetTouches([]ebitenmcp.Touch{{ID: 1, X: width - 80, Y: 40}})
	d.Tick(4)
	inject.SetTouches(nil)
	d.Tick(1)
	// A new contact uses the old slot while the mouse reports the first tap.
	inject.SetTouches([]ebitenmcp.Touch{{ID: 1, X: 48, Y: boardTop + 30}})
	inject.MouseDown(ebiten.MouseButtonLeft)
	d.Tick(1)
	d.WithGame(func(ebitenGame ebiten.Game) {
		if got := ebitenGame.(*game).locale; got != osk.EsES {
			t.Errorf("locale after a reused touch ID and release echo = %s, want %s", got, osk.EsES)
		}
	})
}

func TestTouchOutsideLocaleKeepsItsMouseEchoOutside(t *testing.T) {
	d := ebitenmcp.T(t)
	inject := d.Runtime().Injector()
	d.WithGame(func(current ebiten.Game) {
		r := current.(*game).view.locale
		x, y := r.Min.X, (r.Min.Y+r.Max.Y)/2
		inject.MoveCursor(float64(x+1), float64(y))
		inject.SetTouches([]ebitenmcp.Touch{{ID: 1, X: x - 1, Y: y}})
	})
	d.Tick(1)
	// Deliver the release and its mouse echo together on the next game update.
	d.WithGame(func(ebiten.Game) {
		inject.SetTouches(nil)
		inject.MouseDown(ebiten.MouseButtonLeft)
	})
	d.Tick(1)
	inject.MouseUp(ebiten.MouseButtonLeft)
	d.Tick(1)
	d.WithGame(func(ebitenGame ebiten.Game) {
		if got := ebitenGame.(*game).locale; got != osk.EnUS {
			t.Errorf("locale after a touch outside the button = %s, want %s", got, osk.EnUS)
		}
	})
}

func checkVisibleStockLayout(t *testing.T, g *game, locale osk.Locale, form osk.Form, kind osk.Kind, action osk.FieldAction) {
	t.Helper()
	expected, err := osk.StockWithKind(locale, form, kind, action)
	if err != nil {
		t.Error(err)
		return
	}

	var want, got []string
	for _, row := range expected.Layers[0].Rows {
		for _, key := range row {
			want = append(want, key.Face())
		}
	}
	for _, key := range g.keyboard.AppendKeys(nil) {
		got = append(got, key.Face())
	}
	if !slices.Equal(got, want) {
		t.Errorf("visible %s %s keys = %q, want %q", locale, form, got, want)
	}
}
