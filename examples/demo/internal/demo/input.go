package demo

import (
	osk "github.com/bstkhq/go-ebiten-osk"
	"github.com/bstkhq/go-ebiten-osk/hook"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type typingInput struct {
	hook *hook.Hook
}

func newTypingInput(enabled bool, openHook func() (*hook.Hook, error)) (typingInput, error) {
	if enabled {
		h, err := openHook()
		return typingInput{hook: h}, err
	}
	return typingInput{}, nil
}

func (in typingInput) keyboardOptions() []osk.Option {
	if in.hook != nil {
		return []osk.Option{in.hook.Option()}
	}
	return nil
}

// readers applies the hook after the board update when the example uses it.
func (in typingInput) readers() (func(ebiten.Key) bool, func([]rune) []rune) {
	if in.hook != nil {
		in.hook.Update()
		return inpututil.IsKeyJustPressed, ebiten.AppendInputChars
	}
	return osk.IsKeyJustPressed, osk.AppendInputChars
}
