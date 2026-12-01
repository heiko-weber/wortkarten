// Package cards berechnet das Kartenraster und zeichnet es als einseitiges
// DIN-A4-PDF.
package cards

import (
	"fmt"
	"math"
)

// Seitenformat DIN A4 im Hochformat, in mm.
const (
	PageWidth  = 210.0
	PageHeight = 297.0
)

// TextPadding ist der Mindestabstand in mm zwischen Zellgrenze und Text.
const TextPadding = 2.0

// Options beschreibt Raster, Schrift und Linien der Karten.
type Options struct {
	Cols        int
	Rows        int
	FontSize    float64 // gewünschte Schriftgröße in pt
	MinFontSize float64 // kleinste erlaubte Schriftgröße in pt
	Margin      float64 // Seitenrand in mm
	LineWidth   float64 // Stärke der Schneidelinien in mm
}

// DefaultOptions liefert das Standardlayout: 4x7 Karten, 14 pt, 5 mm Rand.
func DefaultOptions() Options {
	return Options{
		Cols:        4,
		Rows:        7,
		FontSize:    14,
		MinFontSize: 8,
		Margin:      5,
		LineWidth:   0.4,
	}
}

func (o Options) validate() error {
	if o.Cols <= 0 {
		return fmt.Errorf("Spaltenzahl (cols) muss größer als 0 sein, ist aber %d", o.Cols)
	}
	if o.Rows <= 0 {
		return fmt.Errorf("Zeilenzahl (rows) muss größer als 0 sein, ist aber %d", o.Rows)
	}

	numbers := []struct {
		name  string
		value float64
	}{
		{"Schriftgröße (font-size)", o.FontSize},
		{"Mindestschriftgröße (min-font-size)", o.MinFontSize},
		{"Seitenrand (margin)", o.Margin},
		{"Linienstärke (line-width)", o.LineWidth},
	}
	for _, n := range numbers {
		if math.IsNaN(n.value) || math.IsInf(n.value, 0) {
			return fmt.Errorf("%s muss eine endliche Zahl sein", n.name)
		}
	}

	switch {
	case o.FontSize <= 0:
		return fmt.Errorf("Schriftgröße (font-size) muss größer als 0 sein, ist aber %g", o.FontSize)
	case o.MinFontSize <= 0:
		return fmt.Errorf("Mindestschriftgröße (min-font-size) muss größer als 0 sein, ist aber %g", o.MinFontSize)
	case o.MinFontSize > o.FontSize:
		return fmt.Errorf("Mindestschriftgröße (min-font-size) %g pt ist größer als die Schriftgröße (font-size) %g pt", o.MinFontSize, o.FontSize)
	case o.Margin < 0:
		return fmt.Errorf("Seitenrand (margin) darf nicht negativ sein, ist aber %g", o.Margin)
	case o.LineWidth <= 0:
		return fmt.Errorf("Linienstärke (line-width) muss größer als 0 sein, ist aber %g", o.LineWidth)
	}
	return nil
}

// Rect ist ein achsenparalleles Rechteck in mm; der Ursprung liegt oben links
// auf der Seite.
type Rect struct {
	X, Y          float64
	Width, Height float64
}

// Line ist eine Strecke in mm.
type Line struct {
	X1, Y1, X2, Y2 float64
}

// Layout ist das berechnete Kartenraster auf der Seite. Alle Längen in mm.
type Layout struct {
	Cols, Rows                int
	Margin                    float64
	UsableWidth, UsableHeight float64
	CellWidth, CellHeight     float64
	// TextInset ist der Abstand zwischen Zellgrenze und Textfläche: der
	// Textabstand zuzüglich der halben Linienstärke, die in die Zelle ragt.
	TextInset float64
}

// NewLayout prüft die Optionen und berechnet daraus das Raster.
func NewLayout(opts Options) (Layout, error) {
	if err := opts.validate(); err != nil {
		return Layout{}, err
	}

	usableWidth := PageWidth - 2*opts.Margin
	usableHeight := PageHeight - 2*opts.Margin
	if usableWidth <= 0 || usableHeight <= 0 {
		return Layout{}, fmt.Errorf(
			"Seitenrand (margin) %g mm lässt auf der Seite %g x %g mm keine nutzbare Fläche übrig",
			opts.Margin, PageWidth, PageHeight)
	}

	l := Layout{
		Cols:         opts.Cols,
		Rows:         opts.Rows,
		Margin:       opts.Margin,
		UsableWidth:  usableWidth,
		UsableHeight: usableHeight,
		CellWidth:    usableWidth / float64(opts.Cols),
		CellHeight:   usableHeight / float64(opts.Rows),
		TextInset:    TextPadding + opts.LineWidth/2,
	}
	if l.CellWidth <= 2*l.TextInset || l.CellHeight <= 2*l.TextInset {
		return Layout{}, fmt.Errorf(
			"Karten von %.2f x %.2f mm bieten nach %.2f mm Textabstand keine Textfläche; "+
				"weniger Spalten oder Zeilen, einen kleineren Rand oder dünnere Linien wählen",
			l.CellWidth, l.CellHeight, l.TextInset)
	}
	return l, nil
}

// Capacity ist die Anzahl der Karten auf der Seite.
func (l Layout) Capacity() int {
	return l.Cols * l.Rows
}

// CheckCapacity meldet einen Fehler, wenn words Wörter nicht auf die Seite
// passen.
func (l Layout) CheckCapacity(words int) error {
	if words > l.Capacity() {
		return fmt.Errorf("CSV enthält %d Wörter, das Layout %dx%d bietet jedoch nur %d Karten",
			words, l.Cols, l.Rows, l.Capacity())
	}
	return nil
}

// Cell liefert die Karte mit dem Index index; gezählt wird zeilenweise von
// links oben.
func (l Layout) Cell(index int) Rect {
	col := index % l.Cols
	row := index / l.Cols
	return Rect{
		X:      l.Margin + float64(col)*l.CellWidth,
		Y:      l.Margin + float64(row)*l.CellHeight,
		Width:  l.CellWidth,
		Height: l.CellHeight,
	}
}

// TextArea liefert die Fläche der Karte index, in der Text stehen darf.
func (l Layout) TextArea(index int) Rect {
	cell := l.Cell(index)
	return Rect{
		X:      cell.X + l.TextInset,
		Y:      cell.Y + l.TextInset,
		Width:  cell.Width - 2*l.TextInset,
		Height: cell.Height - 2*l.TextInset,
	}
}

// GridLines liefert die Schneidelinien: jede senkrechte und waagerechte Linie
// des Rasters einschließlich der Außenkontur genau einmal und in voller Länge.
func (l Layout) GridLines() []Line {
	left, top := l.Margin, l.Margin
	right, bottom := l.Margin+l.UsableWidth, l.Margin+l.UsableHeight

	lines := make([]Line, 0, l.Cols+l.Rows+2)
	for col := 0; col <= l.Cols; col++ {
		x := left + float64(col)*l.CellWidth
		if col == l.Cols {
			x = right
		}
		lines = append(lines, Line{X1: x, Y1: top, X2: x, Y2: bottom})
	}
	for row := 0; row <= l.Rows; row++ {
		y := top + float64(row)*l.CellHeight
		if row == l.Rows {
			y = bottom
		}
		lines = append(lines, Line{X1: left, Y1: y, X2: right, Y2: y})
	}
	return lines
}
