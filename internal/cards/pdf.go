package cards

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/phpdave11/gofpdf"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/text/unicode/norm"

	"github.com/heiko-weber/wortkarten/assets"
)

const (
	fontFamily = "DejaVuSans"
	fontStyle  = "B"
)

// WriteFile erzeugt das PDF und schreibt es nach path. Die Datei wird erst
// angelegt, wenn das PDF vollständig erzeugt werden konnte.
func WriteFile(path string, words []string, opts Options) error {
	var buf bytes.Buffer
	if err := Render(&buf, words, opts); err != nil {
		return err
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("Ausgabedatei kann nicht geschrieben werden: %w", err)
	}
	return nil
}

// Render zeichnet das Kartenraster mit je einem Wort pro Karte auf genau eine
// DIN-A4-Seite und schreibt das PDF nach w. Überzählige Karten bleiben leer.
func Render(w io.Writer, words []string, opts Options) error {
	layout, err := NewLayout(opts)
	if err != nil {
		return err
	}
	if err := layout.CheckCapacity(len(words)); err != nil {
		return err
	}

	doc, err := newDocument()
	if err != nil {
		return err
	}
	doc.drawGrid(layout, opts.LineWidth)
	for i, word := range words {
		if err := doc.drawWord(word, layout.TextArea(i), opts); err != nil {
			return err
		}
	}
	return doc.write(w)
}

// document ist eine einzelne DIN-A4-Seite. Gezeichnet wird ausschließlich mit
// absoluten Koordinaten; automatische Seitenumbrüche sind abgeschaltet.
type document struct {
	pdf  *gofpdf.Fpdf
	font *sfnt.Font
	// Ober- und Unterlänge der Schrift als Anteil der Schriftgröße; die
	// Unterlänge ist negativ.
	ascent, descent float64
}

func newDocument() (*document, error) {
	font, err := sfnt.Parse(assets.DejaVuSansBold)
	if err != nil {
		return nil, fmt.Errorf("eingebettete Schrift kann nicht gelesen werden: %w", err)
	}

	pdf := gofpdf.NewCustom(&gofpdf.InitType{
		OrientationStr: "P",
		UnitStr:        "mm",
		Size:           gofpdf.SizeType{Wd: PageWidth, Ht: PageHeight},
	})
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddUTF8FontFromBytes(fontFamily, fontStyle, assets.DejaVuSansBold)
	pdf.AddPage()
	pdf.SetFont(fontFamily, fontStyle, DefaultOptions().FontSize)
	if err := pdf.Error(); err != nil {
		return nil, fmt.Errorf("PDF kann nicht vorbereitet werden: %w", err)
	}

	desc := pdf.GetFontDesc(fontFamily, fontStyle)
	return &document{
		pdf:     pdf,
		font:    font,
		ascent:  float64(desc.Ascent) / 1000,
		descent: float64(desc.Descent) / 1000,
	}, nil
}

func (d *document) drawGrid(layout Layout, lineWidth float64) {
	d.pdf.SetDrawColor(0, 0, 0)
	d.pdf.SetLineWidth(lineWidth)
	// Überstehende Linienenden schließen die Ecken der Außenkontur.
	d.pdf.SetLineCapStyle("square")
	for _, line := range layout.GridLines() {
		d.pdf.Line(line.X1, line.Y1, line.X2, line.Y2)
	}
}

// textSize liefert Breite und Höhe von text in mm je pt Schriftgröße. Die
// Höhe umfasst Ober- und Unterlänge der Schrift.
func (d *document) textSize(text string) (widthPerPt, heightPerPt float64) {
	widthPerPt = float64(d.pdf.GetStringSymbolWidth(text)) / 1000 / pointsPerMM
	heightPerPt = (d.ascent - d.descent) / pointsPerMM
	return widthPerPt, heightPerPt
}

// fitWord bestimmt die Schriftgröße in pt, mit der word in area passt.
func (d *document) fitWord(word string, area Rect, opts Options) (float64, error) {
	if r, found := unsupportedRune(d.font, word); found {
		return 0, fmt.Errorf("Wort %q enthält das Zeichen %q (%U), das die eingebettete Schrift nicht darstellen kann", word, r, r)
	}

	widthPerPt, heightPerPt := d.textSize(word)
	size, ok := fitFontSize(widthPerPt, heightPerPt, area.Width, area.Height, opts.FontSize, opts.MinFontSize)
	if !ok {
		return 0, fmt.Errorf(
			"Wort %q passt auch mit der Mindestschriftgröße %g pt nicht in die Karte: "+
				"benötigt %.1f x %.1f mm, verfügbar sind %.1f x %.1f mm",
			word, opts.MinFontSize,
			widthPerPt*opts.MinFontSize, heightPerPt*opts.MinFontSize,
			area.Width, area.Height)
	}
	return size, nil
}

// drawWord setzt word horizontal und vertikal zentriert in area.
func (d *document) drawWord(word string, area Rect, opts Options) error {
	// Die Schrift enthält Umlaute als fertige Zeichen; zerlegte Formen
	// (a + Trema) würden falsch vermessen.
	word = norm.NFC.String(word)
	if word == "" {
		return nil
	}

	size, err := d.fitWord(word, area, opts)
	if err != nil {
		return err
	}

	widthPerPt, _ := d.textSize(word)
	x := area.X + (area.Width-widthPerPt*size)/2
	baseline := area.Y + area.Height/2 + (d.ascent+d.descent)/2*size/pointsPerMM

	d.pdf.SetFontSize(size)
	d.pdf.Text(x, baseline, word)
	return nil
}

func (d *document) write(w io.Writer) error {
	if n := d.pdf.PageCount(); n != 1 {
		return fmt.Errorf("interner Fehler: das PDF hätte %d Seiten statt genau einer", n)
	}
	if err := d.pdf.Output(w); err != nil {
		return fmt.Errorf("PDF kann nicht erzeugt werden: %w", err)
	}
	return nil
}
