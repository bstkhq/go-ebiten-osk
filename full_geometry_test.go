package osk_test

import (
	"fmt"
	"image"
	"math"
	"testing"

	osk "github.com/bstkhq/go-ebiten-osk"
)

func TestFullTextAndEmailShareTheLetterGrid(t *testing.T) {
	for _, locale := range osk.StockLocales() {
		t.Run(string(locale), func(t *testing.T) {
			for _, rect := range []image.Rectangle{image.Rect(0, 240, 960, 540), image.Rect(7, 3, 504, 242)} {
				text := newKindBoard(t, locale, osk.Full, osk.KindText, osk.ActionGo)
				email := newKindBoard(t, locale, osk.Full, osk.KindEmail, osk.ActionGo)
				text.SetRect(rect)
				email.SetRect(rect)
				pitch := checkFullLetterGrid(t, text, ",")
				checkFullLetterGrid(t, email, "@")
				if locale == osk.EsES {
					text.key(t, "Ir")
					email.key(t, "Ir")
				}

				if comma, at := text.key(t, ",").Rect, email.key(t, "@").Rect; comma != at {
					t.Errorf("comma at %v and @ at %v should occupy the same slot", comma, at)
				}
				if textSpace, emailSpace := roleKey(t, text, osk.RoleSpace), roleKey(t, email, osk.RoleSpace); textSpace != emailSpace {
					t.Errorf("Text Space at %v and Email Space at %v should occupy the same slots", textSpace, emailSpace)
				}
				if locale == osk.EnUS {
					checkFullBoardGap(t, email)
				}
				checkFullLayerWidths(t, text, pitch)
			}
		})
	}
}

func checkFullLetterGrid(t *testing.T, b board, context string) float64 {
	t.Helper()
	keys := b.AppendKeys(nil)
	checkKeyGeometry(t, b, keys)
	first, last := keys[0].Rect, keys[0].Rect
	var count int
	for _, key := range keys {
		if key.Rect.Min.Y != first.Min.Y {
			break
		}
		last = key.Rect
		count++
	}
	pitch := float64(last.Max.X-first.Min.X) / float64(count)
	var controls []image.Rectangle
	for _, key := range keys {
		if key.Role() == osk.RoleControl {
			controls = append(controls, key.Rect)
		}
		checkFullKeyWidth(t, key, pitch)
	}

	digits, action := b.key(t, "123").Rect, roleKey(t, b, osk.RoleAction)
	if len(controls) != 2 {
		t.Fatalf("letters layer has %d controls, want Shift and erase", len(controls))
	}
	shift, erase := controls[0], controls[1]
	if digits.Min.X != shift.Min.X || digits.Max.X != shift.Max.X ||
		action.Min.X != erase.Min.X || action.Max.X != erase.Max.X ||
		digits.Min.X != first.Min.X || action.Max.X != last.Max.X {
		t.Errorf("top row from %d to %d, Shift and 123 %v and %v, erase and action %v and %v",
			first.Min.X, last.Max.X, shift, digits, erase, action)
	}

	key, space, dot := b.key(t, context).Rect, roleKey(t, b, osk.RoleSpace), b.key(t, ".").Rect
	if key.Min.Y != space.Min.Y || dot.Min.Y != space.Min.Y || key.Max.X != space.Min.X || space.Max.X != dot.Min.X {
		t.Errorf("want adjacent %s, Space and dot, got %v, %v and %v", context, key, space, dot)
	}
	b.tap(t, 1, context)
	b.Update()
	if b.typed() != context {
		t.Errorf("tapping %q typed %q", context, b.typed())
	}
	return pitch
}

func checkFullLayerWidths(t *testing.T, b board, pitch float64) {
	t.Helper()
	switchLayer(t, b, "123")
	for _, key := range b.AppendKeys(nil) {
		checkFullKeyWidth(t, key, pitch)
	}
	for _, key := range b.AppendKeys(nil) {
		if key.Role() == osk.RoleLayerSwitch && key.Face() != "ABC" {
			switchLayer(t, b, key.Face())
			for _, accentKey := range b.AppendKeys(nil) {
				checkFullKeyWidth(t, accentKey, pitch)
			}
			break
		}
	}
}

func checkFullKeyWidth(t *testing.T, key osk.PlacedKey, pitch float64) {
	t.Helper()
	want := stockWidth(key)
	if math.Abs(float64(key.Rect.Dx())-want*pitch) > 1.1 {
		t.Errorf("%q width = %d, want %g slots at pitch %.2f", key.Face(), key.Rect.Dx(), want, pitch)
	}
}

func stockWidth(key osk.PlacedKey) float64 {
	switch key.Role() {
	case osk.RoleSpace:
		return 4
	case osk.RoleControl, osk.RoleAction, osk.RoleLayerSwitch:
		return 1.5
	default:
		return 1
	}
}

func roleKey(t *testing.T, b board, role osk.Role) image.Rectangle {
	t.Helper()
	for _, key := range b.AppendKeys(nil) {
		if key.Role() == role {
			return key.Rect
		}
	}
	t.Fatalf("the keyboard shows no %v key", role)
	return image.Rectangle{}
}

func checkFullBoardGap(t *testing.T, b board) {
	t.Helper()
	digits, at := b.key(t, "123").Rect, b.key(t, "@").Rect
	if digits.Max.X >= at.Min.X {
		t.Fatalf("want a gap between 123 and @, got %v and %v", digits, at)
	}
	b.touchAt(2, (digits.Max.X+at.Min.X)/2, digits.Min.Y+digits.Dy()/2)
	b.Update()
	if events := b.AppendEvents(nil); len(events) != 0 || !b.PointerTaken(2) {
		t.Errorf("touching the gap gave events %v and taken %t, want no events and taken",
			events, b.PointerTaken(2))
	}
}

func TestFullSpanishEnterShowsTheReturnIcon(t *testing.T) {
	for _, kind := range []osk.Kind{osk.KindText, osk.KindEmail} {
		b := newKindBoard(t, osk.EsES, osk.Full, kind, osk.ActionEnter)
		if icon := b.key(t, "Intro").Icon; icon != osk.IconAction {
			t.Errorf("kind %v shows Intro with icon %v, want the return icon", kind, icon)
		}
		checkLocalizedAction(t, b, osk.ActionEnter, "Intro")
	}
	b := newKindBoard(t, osk.EsES, osk.Full, osk.KindEmail, osk.ActionGo)
	if icon := b.key(t, "Ir").Icon; icon != "" {
		t.Errorf("Ir shows icon %v, want the localized label", icon)
	}
	checkLocalizedAction(t, b, osk.ActionGo, "Ir")
}

func TestSwitchingStockLayoutsKeepsTheSameSlots(t *testing.T) {
	b := compactBoard(t)
	for _, width := range []int{960, 497, 338, 642, 646, 1282} {
		rect := image.Rect(7, 3, 7+width, 242)
		var referenceSpace image.Rectangle
		b.SetRect(rect)
		for _, locale := range osk.StockLocales() {
			for _, form := range []osk.Form{osk.Compact, osk.Full} {
				for _, kind := range []osk.Kind{osk.KindText, osk.KindEmail} {
					t.Run(fmt.Sprintf("%d/%s/%s/%v", rect.Dx(), locale, form, kind), func(t *testing.T) {
						layout, err := osk.StockWithKind(locale, form, kind, osk.ActionGo)
						if err != nil {
							t.Fatal(err)
						}
						if err := b.SetLayout(layout); err != nil {
							t.Fatal(err)
						}
						b.Update()
						checkStockSlots(t, b, 1.5, &referenceSpace)
						switchLayer(t, b, "123")
						checkStockSlots(t, b, 0, &referenceSpace)
					})
				}
			}
		}
	}
}

func checkStockSlots(t *testing.T, b board, thirdRowStart float64, referenceSpace *image.Rectangle) {
	t.Helper()
	rect := b.Rect()
	pitch := float64(rect.Dx()) / 10
	column := func(n float64) int { return rect.Min.X + int(math.Round(n*float64(rect.Dx())/10)) }
	rowStarts := []float64{0, 0, thirdRowStart}
	keys := b.AppendKeys(nil)
	for _, key := range keys {
		// Identify the nearest half-slot, then check both edges against the
		// exact rational grid, including ties between two physical pixels.
		halfSlot := math.Round(2 * float64(key.Rect.Min.X-rect.Min.X) / pitch)
		start := halfSlot / 2
		if key.Rect.Min.X != column(start) || key.Rect.Max.X != column(start+stockWidth(key)) {
			t.Errorf("%q at %v, want x=%d..%d", key.Face(), key.Rect, column(start), column(start+stockWidth(key)))
		}
		if len(rowStarts) == 0 || key.Role() != osk.RoleCharacter {
			continue
		}
		row := 3 - len(rowStarts)
		top := rect.Min.Y + row*rect.Dy()/4
		if key.Rect.Min.Y != top {
			continue
		}
		if key.Rect.Min.X != column(rowStarts[0]) {
			t.Errorf("row %d begins at %d, want %d", row, key.Rect.Min.X, column(rowStarts[0]))
		}
		rowStarts = rowStarts[1:]
	}
	if len(rowStarts) != 0 || len(keys) < 10 || keys[9].Rect.Max.X != rect.Max.X || keys[9].Rect.Min.Y != rect.Min.Y {
		t.Fatal("want ten keys across the top and three character rows")
	}
	space := roleKey(t, b, osk.RoleSpace)
	if referenceSpace.Empty() {
		*referenceSpace = space
	}
	if space != *referenceSpace {
		t.Errorf("switch moved Space from %v to %v", *referenceSpace, space)
	}
	if space.Min.X != column(3.5) || space.Max.X != column(7.5) {
		t.Errorf("space at %v, want x=%d..%d", space, column(3.5), column(7.5))
	}
}
