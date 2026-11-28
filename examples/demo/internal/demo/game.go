package demo

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/tinne26/etxt"

	osk "github.com/bstkhq/go-ebiten-osk"
	"github.com/bstkhq/go-ebiten-osk/hook"
	"github.com/bstkhq/go-ebiten-osk/internal/pointerecho"
	"github.com/bstkhq/go-ebiten-osk/paint"
)

const width, height = 960, 540

var (
	background = color.RGBA{0x24, 0x27, 0x2d, 0xff}
	ink        = color.RGBA{0xf1, 0xf2, 0xf4, 0xff}
)

// game is a form and the keyboard that types into its fields.
type game struct {
	keyboard                 *osk.Keyboard
	painter                  *paint.Painter
	custom                   customPainter
	look                     int
	text                     *etxt.Renderer
	view                     viewport
	density                  float64
	values                   [len(fields)][]rune
	active                   int
	actions                  []osk.FieldAction
	submissions              int
	locale                   osk.Locale
	form                     osk.Form
	preferredForm            osk.Form
	touches, previousTouches []ebiten.TouchID
	recentTouches            pointerecho.History
	mouseTap                 *mouseTap
	input                    typingInput
	visibility               keyboardVisibility
}

func newGame(useHook bool, openHook func() (*hook.Hook, error)) (*game, error) {
	g := &game{}
	if err := g.setup(useHook, openHook); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *game) setup(useHook bool, openHook func() (*hook.Hook, error)) error {
	input, err := newTypingInput(useHook, openHook)
	if err != nil {
		return err
	}
	layout, err := osk.Stock(osk.EnUS, osk.Compact)
	if err != nil {
		return err
	}

	keyboard, err := osk.New(layout, append(input.keyboardOptions(), osk.WithActionHandler(g.queueAction))...)
	if err != nil {
		return err
	}

	*g = game{
		keyboard:      keyboard,
		painter:       paint.New(paint.Dark()),
		custom:        customPainter{text: newText()},
		text:          newText(),
		density:       1,
		locale:        osk.EnUS,
		preferredForm: osk.Compact,
		input:         input,
		visibility:    keyboardVisibility{shown: true, animated: true},
	}
	g.resize(width, height)
	return nil
}

func newText() *etxt.Renderer {
	text := etxt.NewRenderer()
	text.SetFont(paint.Dark().Font)
	text.SetColor(ink)
	text.SetAlign(etxt.Center)

	// The physical keyboard types what it likes: a character the font lacks is drawn as the
	// font's mark for a missing one, where etxt would otherwise panic.
	text.Glyph().SetMissHandler(etxt.OnMissNotdef)

	return text
}

func (g *game) Update() error {
	if err := g.handlePointer(); err != nil {
		return err
	}
	if err := g.chooseLayout(); err != nil {
		return err
	}
	g.visibility.update(g.keyboard)
	g.actions = g.actions[:0]
	g.keyboard.Update()
	justPressed, appendChars := g.input.readers()

	if justPressed(ebiten.KeyF2) {
		g.cycleLook()
	}

	value := g.values[g.active]
	if justPressed(ebiten.KeyBackspace) {
		value = value[:max(len(value)-1, 0)]
	}
	g.values[g.active] = appendChars(value)

	// Apply the action after editing the current field. The same on-screen
	// press also appears as Enter in either input mode.
	if len(g.actions) == 0 && justPressed(ebiten.KeyEnter) {
		g.queueAction(fields[g.active].action)
	}
	return g.handleActions()
}

func (g *game) cycleLook() {
	g.look = (g.look + 1) % 3
	switch g.look {
	case 0:
		g.painter.SetTheme(paint.Dark())
	case 1:
		g.painter.SetTheme(paint.Light())
	}
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(background)
	g.drawFields(screen)
	g.drawControls(screen)
	if g.look == 2 {
		g.custom.Draw(screen, g.keyboard)
		return
	}
	g.painter.Draw(screen, g.keyboard)
}

func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	density := ebiten.Monitor().DeviceScaleFactor()
	g.density = density
	g.keyboard.SetPointerScale(density)
	w := max(1, int(float64(outsideWidth)*density))
	h := max(1, int(float64(outsideHeight)*density))
	if g.view.screen != image.Pt(w, h) {
		g.resize(w, h)
	}
	return w, h
}

func (g *game) resize(w, h int) {
	g.view = layoutViewport(w, h)
	g.keyboard.SetRect(g.view.board)
	g.custom.scale = g.view.scale
	g.custom.text.SetSize(19 * g.view.scale)
}

// Run starts the demo, reading through Ebitengine when useHook is true.
func Run(useHook bool) error {
	g, err := newGame(useHook, hook.New)
	if err != nil {
		return err
	}

	ebiten.SetWindowSize(windowSize(ebiten.Monitor().Size()))
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("go-ebiten-osk: demo")

	return ebiten.RunGame(g)
}
