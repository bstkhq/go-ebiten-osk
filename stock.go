package osk

import (
	"fmt"
	"maps"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
)

// StockLocales lists the available locales in ascending order by tag.
func StockLocales() []Locale {
	return slices.Sorted(maps.Keys(stock))
}

// Stock is the layout the library ships for a locale in a form.
func Stock(locale Locale, form Form) (Layout, error) {
	return StockWithAction(locale, form, ActionEnter)
}

// StockWithAction looks up a stock text layout with the requested field action.
// Compact text layouts have no action key.
func StockWithAction(locale Locale, form Form, action FieldAction) (Layout, error) {
	return StockWithKind(locale, form, KindText, action)
}

// StockWithKind looks up a stock layout for the field. Full email layouts show
// @ on the letters layer. Compact email uses the compact text layout. Number
// uses the same localized pad in either form. Pass the layout to [New] or
// [Keyboard.SetLayout] to select the kind for a keyboard.
func StockWithKind(locale Locale, form Form, kind Kind, action FieldAction) (Layout, error) {
	if !action.valid() {
		return Layout{}, fmt.Errorf("osk: unknown field action %v", action)
	}
	if kind > KindNumber {
		return Layout{}, fmt.Errorf("osk: unknown kind %d", kind)
	}
	build, ok := stock[locale]
	if !ok || (form != Compact && form != Full) {
		return Layout{}, fmt.Errorf("osk: no stock %v layout for the locale %q", form, locale)
	}

	if form == Compact && kind != KindNumber {
		return build.compact(), nil
	}
	return build.full(kind, action), nil
}

var stock = map[Locale]struct {
	compact func() Layout
	full    func(Kind, FieldAction) Layout
}{
	FrFR: {compactFrFR, fullFrFR},
	PtPT: {compactPtPT, fullPtPT},
	CaES: {compactCaES, fullCaES},
	EnUS: {compactEnUS, fullEnUS},
	EsES: {compactEsES, fullEsES},
	EnGB: {compactEnGB, fullEnGB},
	DeDE: {compactDeDE, fullDeDE},
	ItIT: {compactItIT, fullItIT},
}

const (
	letters = "letters"
	digits  = "digits"
)

func compactEnUS() Layout {
	return american.compact(positionsEnUS())
}

func compactEsES() Layout { return spanish.compact(positionsEsES()) }

func layerSwitch(name, label string) Key {
	return Key{Do: SwitchLayer(name), Label: label, Weight: stockControlWidth}
}

func characters(row string) []Key {
	keys := make([]Key, 0, len(row))

	for _, character := range row {
		keys = append(keys, Key{Do: Type(string(character))})
	}

	return keys
}

// positionsEnUS is the base level of a US physical board, and its capitals: with caps lock a
// capital letter presses its letter's key and nothing else.
func positionsEnUS() Positions {
	return withLettersAndDigits(Positions{
		' ': ebiten.KeySpace,
		'`': ebiten.KeyBackquote, '-': ebiten.KeyMinus, '=': ebiten.KeyEqual,
		'[': ebiten.KeyBracketLeft, ']': ebiten.KeyBracketRight, '\\': ebiten.KeyBackslash,
		';': ebiten.KeySemicolon, '\'': ebiten.KeyQuote,
		',': ebiten.KeyComma, '.': ebiten.KeyPeriod, '/': ebiten.KeySlash,
	})
}

// positionsEsES follows the Spanish physical positions checked against
// xkeyboard-config's es(basic), including the positions of the standalone grave
// and acute marks. Composed letters type text without pressing those positions.
func positionsEsES() Positions {
	return withLettersAndDigits(Positions{
		' ': ebiten.KeySpace,
		'ñ': ebiten.KeySemicolon, 'Ñ': ebiten.KeySemicolon,
		'ç': ebiten.KeyBackslash, 'Ç': ebiten.KeyBackslash,
		'º': ebiten.KeyBackquote, '<': ebiten.KeyIntlBackslash,
		'\'': ebiten.KeyMinus, '¡': ebiten.KeyEqual,
		'`': ebiten.KeyBracketLeft, '+': ebiten.KeyBracketRight,
		'´': ebiten.KeyQuote,
		',': ebiten.KeyComma, '.': ebiten.KeyPeriod, '-': ebiten.KeySlash,
	})
}

func withLettersAndDigits(base Positions) Positions {
	positions := make(Positions, len(base)+52+10)
	maps.Copy(positions, base)
	for letter := 'a'; letter <= 'z'; letter++ {
		key := ebiten.KeyA + ebiten.Key(letter-'a')
		positions[letter] = key
		positions[letter-'a'+'A'] = key
	}

	for digit := '0'; digit <= '9'; digit++ {
		positions[digit] = ebiten.KeyDigit0 + ebiten.Key(digit-'0')
	}

	return positions
}
