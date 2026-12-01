package cards

import (
	"math"
	"strings"
	"testing"
)

const tolerance = 1e-9

func approx(a, b float64) bool {
	return math.Abs(a-b) <= tolerance
}

func TestPageIsA4(t *testing.T) {
	if !approx(PageWidth, 210) || !approx(PageHeight, 297) {
		t.Errorf("Seite = %g x %g mm, erwartet 210 x 297 mm", PageWidth, PageHeight)
	}
}

func TestDefaultLayout(t *testing.T) {
	l, err := NewLayout(DefaultOptions())
	if err != nil {
		t.Fatalf("NewLayout() Fehler: %v", err)
	}

	checks := []struct {
		name      string
		got, want float64
	}{
		{"UsableWidth", l.UsableWidth, 200},
		{"UsableHeight", l.UsableHeight, 287},
		{"CellWidth", l.CellWidth, 50},
		{"CellHeight", l.CellHeight, 41},
	}
	for _, c := range checks {
		if !approx(c.got, c.want) {
			t.Errorf("%s = %g mm, erwartet %g mm", c.name, c.got, c.want)
		}
	}
	if l.Capacity() != 28 {
		t.Errorf("Capacity() = %d, erwartet 28", l.Capacity())
	}
}

func TestNewLayoutRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name    string
		change  func(*Options)
		wantErr string
	}{
		{"keine Spalten", func(o *Options) { o.Cols = 0 }, "cols"},
		{"negative Spalten", func(o *Options) { o.Cols = -1 }, "cols"},
		{"keine Zeilen", func(o *Options) { o.Rows = 0 }, "rows"},
		{"negative Zeilen", func(o *Options) { o.Rows = -3 }, "rows"},
		{"Schriftgröße null", func(o *Options) { o.FontSize = 0 }, "font-size"},
		{"Schriftgröße negativ", func(o *Options) { o.FontSize = -14 }, "font-size"},
		{"Schriftgröße NaN", func(o *Options) { o.FontSize = math.NaN() }, "font-size"},
		{"Schriftgröße unendlich", func(o *Options) { o.FontSize = math.Inf(1) }, "font-size"},
		{"Mindestschriftgröße null", func(o *Options) { o.MinFontSize = 0 }, "min-font-size"},
		{"Mindestschriftgröße über Schriftgröße", func(o *Options) { o.MinFontSize = 15 }, "min-font-size"},
		{"Rand negativ", func(o *Options) { o.Margin = -1 }, "margin"},
		{"Rand NaN", func(o *Options) { o.Margin = math.NaN() }, "margin"},
		{"Rand verbraucht die Breite", func(o *Options) { o.Margin = 105 }, "margin"},
		{"Rand größer als die Seite", func(o *Options) { o.Margin = 200 }, "margin"},
		{"Linienstärke null", func(o *Options) { o.LineWidth = 0 }, "line-width"},
		{"Linienstärke negativ", func(o *Options) { o.LineWidth = -0.4 }, "line-width"},
		{"zu viele Spalten für den Textabstand", func(o *Options) { o.Cols = 50 }, "Textfläche"},
		{"zu viele Zeilen für den Textabstand", func(o *Options) { o.Rows = 72 }, "Textfläche"},
		{"Linien füllen die Karte", func(o *Options) { o.LineWidth = 40 }, "Textfläche"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := DefaultOptions()
			tt.change(&opts)

			_, err := NewLayout(opts)
			if err == nil {
				t.Fatalf("NewLayout(%+v) lieferte keinen Fehler", opts)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Fehler = %q, erwartet Text %q", err, tt.wantErr)
			}
		})
	}
}

func TestNewLayoutAcceptsZeroMargin(t *testing.T) {
	opts := DefaultOptions()
	opts.Margin = 0

	l, err := NewLayout(opts)
	if err != nil {
		t.Fatalf("NewLayout() Fehler: %v", err)
	}
	if !approx(l.UsableWidth, PageWidth) || !approx(l.UsableHeight, PageHeight) {
		t.Errorf("Nutzfläche = %g x %g mm, erwartet die ganze Seite", l.UsableWidth, l.UsableHeight)
	}
}

func TestCellsAreEqualAndInsidePage(t *testing.T) {
	layouts := []Options{
		DefaultOptions(),
		{Cols: 3, Rows: 7, FontSize: 14, MinFontSize: 8, Margin: 7.5, LineWidth: 0.3},
		{Cols: 1, Rows: 1, FontSize: 14, MinFontSize: 8, Margin: 0, LineWidth: 0.5},
		{Cols: 7, Rows: 13, FontSize: 10, MinFontSize: 6, Margin: 12, LineWidth: 0.4},
	}

	for _, opts := range layouts {
		l, err := NewLayout(opts)
		if err != nil {
			t.Fatalf("NewLayout(%+v) Fehler: %v", opts, err)
		}

		first := l.Cell(0)
		for i := range l.Capacity() {
			cell := l.Cell(i)
			if !approx(cell.Width, first.Width) || !approx(cell.Height, first.Height) {
				t.Errorf("%dx%d: Karte %d ist %g x %g mm, Karte 0 ist %g x %g mm",
					l.Cols, l.Rows, i, cell.Width, cell.Height, first.Width, first.Height)
			}
			assertInside(t, "Karte", cell, Rect{Width: PageWidth, Height: PageHeight})

			text := l.TextArea(i)
			if text.Width <= 0 || text.Height <= 0 {
				t.Errorf("%dx%d: Textfläche %d ist leer: %+v", l.Cols, l.Rows, i, text)
			}
			assertInside(t, "Textfläche", text, cell)
			if inset := text.X - cell.X; inset < TextPadding {
				t.Errorf("%dx%d: Textabstand %g mm ist kleiner als %g mm", l.Cols, l.Rows, inset, TextPadding)
			}
		}

		last := l.Cell(l.Capacity() - 1)
		if !approx(last.X+last.Width, PageWidth-l.Margin) || !approx(last.Y+last.Height, PageHeight-l.Margin) {
			t.Errorf("%dx%d: letzte Karte endet bei (%g, %g), erwartet (%g, %g)",
				l.Cols, l.Rows, last.X+last.Width, last.Y+last.Height, PageWidth-l.Margin, PageHeight-l.Margin)
		}
	}
}

func assertInside(t *testing.T, what string, inner, outer Rect) {
	t.Helper()
	if inner.X < outer.X-tolerance || inner.Y < outer.Y-tolerance ||
		inner.X+inner.Width > outer.X+outer.Width+tolerance ||
		inner.Y+inner.Height > outer.Y+outer.Height+tolerance {
		t.Errorf("%s %+v liegt nicht innerhalb von %+v", what, inner, outer)
	}
}

func TestCellOrderIsRowMajor(t *testing.T) {
	l, err := NewLayout(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		index int
		x, y  float64
	}{
		{0, 5, 5},
		{3, 155, 5},
		{4, 5, 46},
		{27, 155, 251},
	}
	for _, tt := range tests {
		cell := l.Cell(tt.index)
		if !approx(cell.X, tt.x) || !approx(cell.Y, tt.y) {
			t.Errorf("Cell(%d) beginnt bei (%g, %g), erwartet (%g, %g)", tt.index, cell.X, cell.Y, tt.x, tt.y)
		}
	}
}

func TestGridLinesDrawEachLineOnce(t *testing.T) {
	l, err := NewLayout(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	lines := l.GridLines()
	if want := (l.Cols + 1) + (l.Rows + 1); len(lines) != want {
		t.Fatalf("GridLines() lieferte %d Linien, erwartet %d", len(lines), want)
	}

	seen := make(map[Line]bool)
	var vertical, horizontal int
	for _, line := range lines {
		if seen[line] {
			t.Errorf("Linie %+v kommt mehrfach vor", line)
		}
		seen[line] = true

		switch {
		case line.X1 == line.X2:
			vertical++
			if !approx(line.Y1, 5) || !approx(line.Y2, 292) {
				t.Errorf("senkrechte Linie %+v reicht nicht von 5 bis 292 mm", line)
			}
		case line.Y1 == line.Y2:
			horizontal++
			if !approx(line.X1, 5) || !approx(line.X2, 205) {
				t.Errorf("waagerechte Linie %+v reicht nicht von 5 bis 205 mm", line)
			}
		default:
			t.Errorf("Linie %+v ist nicht achsenparallel", line)
		}
	}
	if vertical != 5 || horizontal != 8 {
		t.Errorf("%d senkrechte und %d waagerechte Linien, erwartet 5 und 8", vertical, horizontal)
	}
}

func TestCheckCapacity(t *testing.T) {
	l, err := NewLayout(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	for _, n := range []int{0, 26, 28} {
		if err := l.CheckCapacity(n); err != nil {
			t.Errorf("CheckCapacity(%d) Fehler: %v", n, err)
		}
	}

	err = l.CheckCapacity(29)
	const want = "CSV enthält 29 Wörter, das Layout 4x7 bietet jedoch nur 28 Karten"
	if err == nil || err.Error() != want {
		t.Errorf("CheckCapacity(29) = %v, erwartet %q", err, want)
	}
}
