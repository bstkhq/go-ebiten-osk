package demo

import (
	"image"
	"math"
)

// viewport holds the drawing and pointer rectangles in device pixels.
type viewport struct {
	screen image.Point
	board  image.Rectangle
	fields [len(fields)]image.Rectangle
	locale image.Rectangle
	scale  float64
	top    int
}

func layoutViewport(w, h int) viewport {
	boardTop := h - min(h*5/9, w*3/5)
	v := viewport{
		screen: image.Pt(w, h),
		board:  image.Rect(0, boardTop, w, h),
		scale:  min(float64(w)/width, float64(h)/height),
	}
	columns := len(fields)
	if h > w {
		const portraitFormHeight = 354
		columns = 1
		v.scale = min(float64(w)/480, float64(boardTop)/portraitFormHeight)
		v.top = max(0, (boardTop-v.px(portraitFormHeight))/2)
	}

	v.locale = image.Rect(w-v.px(176), v.top+v.px(16), w-v.px(16), v.top+v.px(70))
	for i := range v.fields {
		col := i % columns
		y := v.top + v.px(103+i/columns*82)
		v.fields[i] = image.Rect(col*w/columns+v.px(16), y, (col+1)*w/columns-v.px(16), y+v.px(54))
	}
	return v
}

func windowSize(displayWidth, displayHeight int) (int, int) {
	// Keep space for desktop window decorations on small screens.
	scale := min(1280.0/width, 0.9*float64(displayWidth)/width, 0.9*float64(displayHeight)/height)
	return max(1, int(width*scale)), max(1, int(height*scale))
}

func (v viewport) px(n int) int {
	return int(math.Round(float64(n) * v.scale))
}
