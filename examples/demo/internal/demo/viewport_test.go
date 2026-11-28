package demo

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestTheDemoLayoutFollowsTheDisplay(t *testing.T) {
	g, err := newGame(false, nil)
	if err != nil {
		t.Fatal(err)
	}
	density := ebiten.Monitor().DeviceScaleFactor()
	for _, outside := range []image.Point{
		{X: 1920, Y: 1080}, {X: 390, Y: 844}, {X: 844, Y: 390}, {X: 640, Y: 641}, {X: 960, Y: 540},
	} {
		w, h := g.Layout(outside.X, outside.Y)
		want := image.Pt(int(float64(outside.X)*density), int(float64(outside.Y)*density))
		if got := image.Pt(w, h); got != want {
			t.Errorf("canvas at %v = %v, want %v", outside, got, want)
		}
		board := g.keyboard.Rect()
		if board.Max != want {
			t.Errorf("keyboard at %v ends at %v, want the bottom right at %v", outside, board.Max, want)
		}
		for index, field := range g.view.fields {
			if field.Empty() || !field.In(image.Rect(0, 0, w, board.Min.Y)) {
				t.Errorf("%s field %v at %v does not fit above the keyboard %v", fields[index].label, field, outside, board)
			}
		}
	}
}

func TestTheDemoStartsWithAWindowThatFitsTheDisplay(t *testing.T) {
	for _, display := range []image.Point{{X: 1920, Y: 1080}, {X: 800, Y: 600}, {X: 1024, Y: 480}} {
		w, h := windowSize(display.X, display.Y)
		if w >= display.X || h >= display.Y || w > 1280 || h > 720 {
			t.Errorf("%dx%d window does not fit within %v with room for decorations", w, h, display)
		}
	}
}
