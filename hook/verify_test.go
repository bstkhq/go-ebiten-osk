//go:build !ebitenosk_nohook

package hook

import (
	"strings"
	"testing"

	driver "github.com/bstkhq/go-ebiten-mcp"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestNewHookPreservesTheKeyboardSnapshot(t *testing.T) {
	for _, tc := range []struct {
		name       string
		firstHeld  ebiten.Key
		wantNoIdle bool
	}{
		{name: "one idle key", firstHeld: ebiten.KeyA + 1},
		{name: "all keys held", firstHeld: ebiten.KeyA, wantNoIdle: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := driver.T(t)
			d.Tick(2)
			var got *Hook
			var err error
			var preserved bool
			d.WithGame(func(ebiten.Game) {
				var before, want inputState
				update(func(s *inputState) {
					before = *s
					clear(s.KeyPressedTimes[:])
					clear(s.KeyReleasedTimes[:])
					previous := stamp() - 1<<inputTimeSubtickBits
					s.KeyPressedTimes[ebiten.KeyA] = previous - 1
					s.KeyReleasedTimes[ebiten.KeyA] = previous
					for key := tc.firstHeld; key <= ebiten.KeyTab; key++ {
						s.KeyPressedTimes[key] = stamp()
						s.KeyReleasedTimes[key] = 0
					}
					want = *s
				})
				defer update(func(s *inputState) {
					s.KeyPressedTimes = before.KeyPressedTimes
					s.KeyReleasedTimes = before.KeyReleasedTimes
				})

				got, err = newHook("v2.9.9")
				update(func(s *inputState) {
					preserved = s.KeyPressedTimes == want.KeyPressedTimes &&
						s.KeyReleasedTimes == want.KeyReleasedTimes
				})
			})

			if !preserved {
				t.Error("the hook changed the engine's keyboard state while probing")
			}
			if tc.wantNoIdle {
				if got != nil || err == nil || !strings.Contains(err.Error(), "no idle physical key") {
					t.Errorf("hook created with every probe key held: %t, error: %v, want the no-idle-key error", got != nil, err)
				}
				return
			}
			if err != nil || got == nil {
				t.Fatalf("the hook rejected a snapshot with an idle key: %v", err)
			}
		})
	}
}
