package demo

import (
	"image"
	"math"
	"testing"

	ebitenmcp "github.com/bstkhq/go-ebiten-mcp"
	osk "github.com/bstkhq/go-ebiten-osk"
	"github.com/bstkhq/go-ebiten-osk/paint"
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

func TestTheDemoPaintsShortEmailRowsInTheCenter(t *testing.T) {
	ebitenmcp.T(t).WithGame(func(running ebiten.Game) {
		g := running.(*game)
		for _, width := range []int{960, 497, 650} {
			g.resize(width, 540)
			screen := ebiten.NewImage(width, 540)
			for _, test := range []struct {
				locale osk.Locale
				row    int
				margin float64
			}{
				{osk.EnUS, 1, 0.5},
				{osk.FrFR, 2, 2},
			} {
				if err := g.showStock(test.locale, osk.Full, 1); err != nil {
					t.Error(err)
					return
				}
				g.Draw(screen)
				board := g.view.board
				scanY := board.Min.Y + board.Dy()/16
				topLeft, topRight := paintedLetterMargins(screen, scanY)
				left, right := paintedLetterMargins(screen, scanY+test.row*board.Dy()/4)
				wantLeft := int(math.Round(test.margin*float64(width)/10)) + topLeft
				wantRight := width - int(math.Round((10-test.margin)*float64(width)/10)) + topRight
				if topLeft >= width/10 || topRight >= width/10 ||
					math.Abs(float64(left-wantLeft)) > 1 || math.Abs(float64(right-wantRight)) > 1 {
					t.Errorf("%s at width %d: painted margins (%d, %d), want (%d, %d) within one pixel", test.locale, width, left, right, wantLeft, wantRight)
				}
			}
			screen.Deallocate()
		}
	})
}

// Scan a single line above the glyphs. Control faces have a different color.
func paintedLetterMargins(screen *ebiten.Image, y int) (int, int) {
	width := screen.Bounds().Dx()
	line := image.NewRGBA(image.Rect(0, 0, width, 1))
	screen.SubImage(image.Rect(0, y, width, y+1)).(*ebiten.Image).ReadPixels(line.Pix)
	face := paint.Dark().Palette.Key
	left, right := width, width
	for x := 0; x < width; x++ {
		if line.RGBAAt(x, 0) == face {
			left = min(left, x)
			right = width - 1 - x
		}
	}
	return left, right
}
