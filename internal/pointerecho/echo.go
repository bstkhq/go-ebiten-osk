// Package pointerecho defines how close two pointer reports must be to be echoes.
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
