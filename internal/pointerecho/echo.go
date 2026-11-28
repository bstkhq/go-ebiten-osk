// Package pointerecho matches mouse presses to recent touch samples.
package pointerecho

import (
	"image"
	"math"
)

// RecentTicks is how long a touch can still match a mouse echo after release.
const RecentTicks = 3

// Near reports whether two points are within 12 device-independent pixels.
func Near(a, b image.Point, scale float64) bool {
	delta := a.Sub(b)
	return math.Hypot(float64(delta.X), float64(delta.Y)) <= 12*scale
}

// History stores the positions reported in each tick, independently of touch ID reuse.
type History struct {
	ticks [RecentTicks + 1]sample
}

type sample struct {
	tick     int64
	contacts []contact
}

type contact struct {
	at    image.Point
	taken bool
}

// Record keeps one touch position and its owner's decision for this tick.
func (h *History) Record(tick int64, at image.Point, taken bool) {
	s := &h.ticks[tick%int64(len(h.ticks))]
	if s.tick != tick {
		s.tick = tick
		s.contacts = s.contacts[:0]
	}
	s.contacts = append(s.contacts, contact{at: at, taken: taken})
}

// Match returns the ownership of the most recent nearby touch, including lifted fingers.
func (h *History) Match(tick int64, at image.Point, scale float64) (taken, matched bool) {
	for t := tick; t >= max(0, tick-RecentTicks); t-- {
		s := &h.ticks[t%int64(len(h.ticks))]
		if s.tick != t {
			continue
		}
		for _, touch := range s.contacts {
			if Near(at, touch.at, scale) {
				return touch.taken, true
			}
		}
	}
	return false, false
}
