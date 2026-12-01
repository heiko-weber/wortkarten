package cards

import (
	"math"
	"strings"
	"testing"
)

func TestFitFontSize(t *testing.T) {
	// Textfläche einer Standardkarte: 50 x 41 mm abzüglich 2 x 2,2 mm.
	const maxWidth, maxHeight = 45.6, 36.6

	tests := []struct {
		name                    string
		widthPerPt, heightPerPt float64
		requested, minimum      float64
		want                    float64
		wantOK                  bool
	}{
		{"passt in gewünschter Größe", 1, 0.4, 14, 8, 14, true},
		{"zu breit, wird in 0,5-pt-Schritten verkleinert", 4, 0.4, 14, 8, 11, true},
		{"zu hoch, wird verkleinert", 1, 3, 14, 8, 12, true},
		{"passt erst mit der Mindestgröße", 5.5, 0.4, 14, 8, 8, true},
		{"Mindestgröße liegt zwischen zwei Schritten", 5.5, 0.4, 14, 8.2, 8.2, true},
		{"auch mit Mindestgröße zu breit", 6, 0.4, 14, 8, 0, false},
		{"auch mit Mindestgröße zu hoch", 1, 5, 14, 8, 0, false},
		{"leerer Text", 0, 0.4, 14, 8, 14, true},
		{"sehr große gewünschte Größe", 4, 0.4, 1e9, 8, 11, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := fitFontSize(tt.widthPerPt, tt.heightPerPt, maxWidth, maxHeight, tt.requested, tt.minimum)
			if ok != tt.wantOK || math.Abs(got-tt.want) > 1e-6 {
				t.Errorf("fitFontSize() = %g, %v; erwartet %g, %v", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func defaultTextArea(t *testing.T) Rect {
	t.Helper()
	layout, err := NewLayout(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	return layout.TextArea(0)
}

func TestFitWordWithEmbeddedFont(t *testing.T) {
	doc, err := newDocument()
	if err != nil {
		t.Fatalf("newDocument() Fehler: %v", err)
	}
	opts := DefaultOptions()
	area := defaultTextArea(t)

	t.Run("kurze Wörter und Umlaute behalten die gewünschte Größe", func(t *testing.T) {
		for _, word := range []string{"Haus", "Äpfel", "Öl", "Übung", "Größe", "ÄÖÜäöüß"} {
			size, err := doc.fitWord(word, area, opts)
			if err != nil {
				t.Errorf("fitWord(%q) Fehler: %v", word, err)
				continue
			}
			if size != opts.FontSize {
				t.Errorf("fitWord(%q) = %g pt, erwartet %g pt", word, size, opts.FontSize)
			}
		}
	})

	t.Run("langes Wort wird verkleinert und passt", func(t *testing.T) {
		const word = "Donaudampfschifffahrt"
		size, err := doc.fitWord(word, area, opts)
		if err != nil {
			t.Fatalf("fitWord(%q) Fehler: %v", word, err)
		}
		if size >= opts.FontSize || size < opts.MinFontSize {
			t.Errorf("fitWord(%q) = %g pt, erwartet eine Größe in [%g, %g)", word, size, opts.MinFontSize, opts.FontSize)
		}

		widthPerPt, heightPerPt := doc.textSize(word)
		if width := widthPerPt * size; width > area.Width {
			t.Errorf("%q ist mit %g pt %g mm breit, verfügbar sind %g mm", word, size, width, area.Width)
		}
		if height := heightPerPt * size; height > area.Height {
			t.Errorf("%q ist mit %g pt %g mm hoch, verfügbar sind %g mm", word, size, height, area.Height)
		}
		if next := size + fontSizeStep; widthPerPt*next <= area.Width {
			t.Errorf("%q würde auch mit %g pt passen, gewählt wurden %g pt", word, next, size)
		}
	})

	t.Run("zu langes Wort ist ein Fehler", func(t *testing.T) {
		const word = "Rindfleischetikettierungsüberwachungsaufgabenübertragungsgesetz"
		_, err := doc.fitWord(word, area, opts)
		if err == nil {
			t.Fatalf("fitWord(%q) lieferte keinen Fehler", word)
		}
		for _, want := range []string{word, "Mindestschriftgröße 8 pt"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("Fehler = %q, erwartet Text %q", err, want)
			}
		}
	})

	t.Run("nicht darstellbare Zeichen sind ein Fehler", func(t *testing.T) {
		for _, word := range []string{"Smiley 😀", "漢字", "Haus\nMaus", "Tab\tulator"} {
			_, err := doc.fitWord(word, area, opts)
			if err == nil || !strings.Contains(err.Error(), "nicht darstellen") {
				t.Errorf("fitWord(%q) Fehler = %v, erwartet einen Hinweis auf das nicht darstellbare Zeichen", word, err)
			}
		}
	})
}
