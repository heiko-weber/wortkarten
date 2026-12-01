package cards

import (
	"math"
	"unicode"

	"golang.org/x/image/font/sfnt"
)

const (
	pointsPerMM = 72.0 / 25.4

	// fontSizeStep ist die Schrittweite in pt, in der zu breite Wörter
	// verkleinert werden.
	fontSizeStep = 0.5
)

// fitFontSize liefert die größte Schriftgröße in pt, mit der ein Text in eine
// Fläche von maxWidth x maxHeight mm passt. Ausgehend von requested wird in
// Schritten von fontSizeStep bis höchstens minimum verkleinert. widthPerPt und
// heightPerPt sind die Textmaße in mm je pt Schriftgröße. Passt der Text auch
// mit minimum nicht, ist ok false.
func fitFontSize(widthPerPt, heightPerPt, maxWidth, maxHeight, requested, minimum float64) (size float64, ok bool) {
	fits := func(size float64) bool {
		return widthPerPt*size <= maxWidth && heightPerPt*size <= maxHeight
	}
	if fits(requested) {
		return requested, true
	}

	// Die Textmaße wachsen linear mit der Schriftgröße. Die passende Größe
	// lässt sich daher direkt bestimmen und auf das Schrittraster abrunden,
	// statt jeden Schritt einzeln zu messen.
	largest := math.Min(maxWidth/widthPerPt, maxHeight/heightPerPt)
	steps := math.Ceil((requested - largest) / fontSizeStep)
	size = math.Max(requested-steps*fontSizeStep, minimum)
	for !fits(size) {
		if size <= minimum {
			return 0, false
		}
		size = math.Max(size-fontSizeStep, minimum)
	}
	return size, true
}

// unsupportedRune liefert das erste Zeichen von text, das mit der Schrift font
// nicht dargestellt werden kann. gofpdf bettet nur Zeichen der Basic
// Multilingual Plane ein und übergeht fehlende Glyphen stillschweigend.
func unsupportedRune(font *sfnt.Font, text string) (rune, bool) {
	var buf sfnt.Buffer
	for _, r := range text {
		if r > 0xFFFF || unicode.IsControl(r) {
			return r, true
		}
		if glyph, err := font.GlyphIndex(&buf, r); err != nil || glyph == 0 {
			return r, true
		}
	}
	return 0, false
}
