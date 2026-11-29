package osk

import (
	"math"
	"strings"
	"unicode"
	"unicode/utf8"
)

type fullLocale struct {
	letterRows, symbolRows [3]string
	space, shift, erase    string
	variants               map[rune]string
	direct                 string
	actionLabels           [ActionSend + 1]string
}

var american = fullLocale{
	letterRows:   [3]string{"qwertyuiop", "asdfghjkl", "zxcvbnm"},
	symbolRows:   [3]string{"1234567890", ",-_'?!@:/&", "`=[]\\;()\""},
	space:        "Space",
	shift:        "Shift",
	erase:        "Delete",
	actionLabels: [...]string{"Enter", "Next", "Done", "Go", "Search", "Send"},
}

func fullEnUS(kind Kind, action FieldAction) Layout {
	return american.layout(positionsEnUS(), kind, action)
}

var spanish = fullLocale{
	letterRows:   [3]string{"qwertyuiop", "asdfghjklñ", "zxcvbnm"},
	symbolRows:   [3]string{"1234567890", ",-_'¿?¡!@+", "`´:;()/º<"},
	variants:     map[rune]string{'a': "á", 'e': "é", 'i': "í", 'o': "ó", 'u': "úü", 'c': "ç"},
	space:        "Espacio",
	shift:        "Mayús",
	erase:        "Borrar",
	actionLabels: [...]string{"Intro", "Siguiente", "Listo", "Ir", "Buscar", "Enviar"},
}

func fullEsES(kind Kind, action FieldAction) Layout {
	return spanish.layout(positionsEsES(), kind, action)
}

func (locale fullLocale) layout(positions Positions, kind Kind, action FieldAction) Layout {
	erase := Key{Do: Erase(), Label: locale.erase, Icon: IconErase, Weight: stockControlWidth}
	submit := Key{Do: Submit(action), Label: locale.actionLabels[action], Weight: stockControlWidth}
	if kind == KindNumber {
		return numberPad(positions, erase, submit)
	}
	if action == ActionEnter {
		submit.Icon = IconAction
	}
	return Layout{Layers: locale.layers(Full, kind, erase, submit), Positions: positions}
}

func (locale fullLocale) compact(positions Positions) Layout {
	erase := Key{Do: Erase(), Label: locale.erase, Weight: stockControlWidth}
	return Layout{Layers: locale.layers(Compact, KindText, erase, Key{}), Positions: positions}
}

func (locale fullLocale) layers(form Form, kind Kind, erase, submit Key) []Layer {
	alpha := locale.letterGrid(form, kind)
	symbols := locale.symbolGrid()
	space := Key{Do: Type(" "), Label: locale.space, Weight: spaceWidth}
	dot := Key{Do: Type(".")}
	alpha[3].put(spaceColumn, space)
	symbols[3].put(spaceColumn, space, dot)
	last := erase
	if form == Full {
		alpha[3].put(spaceColumn+spaceWidth, dot)
		alpha[2].put(rightControlColumn, erase)
		symbols[2].put(rightControlColumn, erase)
		last = submit
	}
	alpha[3].put(rightControlColumn, last)
	symbols[3].put(rightControlColumn, last)
	layers := []Layer{alpha.layer(letters), symbols.layer(digits)}
	for _, layer := range layers {
		locale.addVariants(layer)
	}
	return layers
}

func (locale fullLocale) letterGrid(form Form, kind Kind) stockGrid {
	var grid stockGrid
	rows := locale.letterRows
	if form == Compact {
		for i, row := range rows {
			rows[i] = strings.ToUpper(row)
		}
	} else {
		grid[2].put(0, Key{Do: Shift(), Label: locale.shift, Icon: IconShift, Weight: stockControlWidth})
	}
	for i, row := range rows {
		keys := characters(row)
		start := (stockRowWidth - float64(len(keys))) / 2
		grid[i].put(start, keys...)
	}
	grid[3].put(0, layerSwitch(digits, "123"))
	grid[3].put(stockControlWidth, characters(locale.direct)...)
	if form == Full {
		context := ","
		if kind == KindEmail {
			context = "@"
		}
		grid[3].put(spaceColumn-1, Key{Do: Type(context)})
	}
	return grid
}

func (locale fullLocale) symbolGrid() stockGrid {
	var grid stockGrid
	grid[0].put(0, characters(locale.symbolRows[0])...)
	grid[1].put(0, characters(locale.symbolRows[1])...)
	third := []rune(locale.symbolRows[2])
	// The first eight symbols share their row with erase in the full form.
	split := min(len(third), int(math.Floor(rightControlColumn)))
	grid[2].put(0, characters(string(third[:split]))...)
	grid[3].put(0, layerSwitch(letters, "ABC"))
	grid[3].put(spaceColumn-float64(len(third)-split), characters(string(third[split:]))...)
	return grid
}

func (locale fullLocale) addVariants(layer Layer) {
	for _, row := range layer.Rows {
		for i := range row {
			if row[i].Role() != RoleCharacter {
				continue
			}
			face, _ := utf8.DecodeRuneInString(row[i].Do.text)
			variants := locale.variants[unicode.ToLower(face)]
			if unicode.IsUpper(face) {
				variants = strings.ToUpper(variants)
			}
			row[i].Do.variants = variants
		}
	}
}

func numberPad(positions Positions, erase, submit Key) Layout {
	erase.Weight, submit.Weight = 1, 1
	return Layout{
		Positions: positions,
		Layers: []Layer{{Name: digits, Rows: [][]Key{
			characters("123"), characters("456"), characters("789"),
			{erase, {Do: Type("0")}, submit},
		}}},
	}
}
