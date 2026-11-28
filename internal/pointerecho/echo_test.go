package pointerecho

import (
	"image"
	"testing"
)

func TestHistoryKeepsTouchPositionsThroughRelease(t *testing.T) {
	var history History
	left, right := image.Pt(20, 40), image.Pt(200, 40)
	history.Record(8, left, true)
	history.Record(9, right, false)

	for _, tc := range []struct {
		name           string
		tick           int64
		at             image.Point
		taken, matched bool
	}{
		{"other finger down", 9, right, false, true},
		{"last tick for released finger", 11, left.Add(image.Pt(24, 0)), true, true},
		{"beyond two-times density radius", 11, left.Add(image.Pt(25, 0)), false, false},
		{"expired", 12, left, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			taken, matched := history.Match(tc.tick, tc.at, 2)
			if taken != tc.taken || matched != tc.matched {
				t.Errorf("Match(%d, %v) = (%v, %v), want (%v, %v)", tc.tick, tc.at, taken, matched, tc.taken, tc.matched)
			}
		})
	}
	history.Record(12, right, true)
	history.Record(12, image.Pt(40, 80), false)
	if taken, matched := history.Match(12, right, 1); !taken || !matched {
		t.Errorf("latest ownership for right contact = (%v, %v), want (true, true)", taken, matched)
	}
	if _, matched := history.Match(12, left, 1); matched {
		t.Error("reusing a history slot retained the previous tick's touch")
	}
}
