package osk

const (
	stockRowWidth      = 10
	stockControlWidth  = 1.5
	rightControlColumn = stockRowWidth - stockControlWidth
	spaceWidth         = 4
	spaceColumn        = rightControlColumn - 1 - spaceWidth
)

// Stock text and email layouts share four rows of ten slots. Each group
// starts at a fixed column, including when a locale leaves a slot empty.
type stockGrid [4]stockRow

type stockRow struct {
	keys []Key
	gaps []float64
	end  float64
}

// put appends keys from left to right; column must be at or beyond the previous group.
func (row *stockRow) put(column float64, keys ...Key) {
	for _, key := range keys {
		row.gaps = append(row.gaps, column-row.end)
		row.keys = append(row.keys, key)
		column += key.weight()
		row.end = column
	}
}

func (grid stockGrid) layer(name string) Layer {
	layer := Layer{Name: name}
	for _, row := range grid {
		layer.Rows = append(layer.Rows, row.keys)
		layer.RowGaps = append(layer.RowGaps, append(row.gaps, stockRowWidth-row.end))
	}
	return layer
}
