package cards

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/ledongthuc/pdf"
)

var testWords = []string{
	"Ameise", "Bär", "Clown", "Drachen", "Erdbeere", "Fußball", "Giraffe",
	"Hüpfburg", "Insel", "Jäger", "Känguru", "Löwe", "Mädchen", "Nashorn",
	"Ölfarbe", "Pinguin", "Qualle", "Rakete", "Schokoladenkuchen", "Tomate",
	"Übung", "Vulkan", "Wörterbuch", "Xylophon", "Yak", "Zitrone",
}

// Rundung der Koordinaten im PDF: zwei Nachkommastellen in pt.
const pdfTolerance = 0.01

func parsePDF(t *testing.T, data []byte) *pdf.Reader {
	t.Helper()
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("PDF ist nicht lesbar: %v", err)
	}
	return r
}

// countPages zählt die Seitenobjekte im Seitenbaum, unabhängig vom
// /Count-Eintrag der Wurzel.
func countPages(node pdf.Value) int {
	switch node.Key("Type").Name() {
	case "Page":
		return 1
	case "Pages":
		kids := node.Key("Kids")
		total := 0
		for i := range kids.Len() {
			total += countPages(kids.Index(i))
		}
		return total
	}
	return 0
}

func assertSinglePage(t *testing.T, r *pdf.Reader) {
	t.Helper()
	root := r.Trailer().Key("Root").Key("Pages")
	if n := root.Key("Count").Int64(); n != 1 {
		t.Errorf("Seitenbaum meldet /Count %d, erwartet 1", n)
	}
	if n := countPages(root); n != 1 {
		t.Errorf("Seitenbaum enthält %d Seitenobjekte, erwartet 1", n)
	}
}

// mediaBox liefert die MediaBox der Seite; sie kann von einem Elternknoten
// geerbt sein.
func mediaBox(t *testing.T, page pdf.Page) [4]float64 {
	t.Helper()
	for node := page.V; !node.IsNull(); node = node.Key("Parent") {
		box := node.Key("MediaBox")
		if box.IsNull() {
			continue
		}
		if box.Len() != 4 {
			t.Fatalf("MediaBox %v hat nicht vier Einträge", box)
		}
		var out [4]float64
		for i := range out {
			out[i] = box.Index(i).Float64()
		}
		return out
	}
	t.Fatal("Seite hat keine MediaBox")
	return [4]float64{}
}

// placedWord ist ein Wort, wie es im PDF steht: Schriftgröße in pt, Position
// des Textanfangs auf der Grundlinie in mm ab der linken oberen Seitenecke.
type placedWord struct {
	text string
	size float64
	x, y float64
}

func placedWords(page pdf.Page) []placedWord {
	var words []placedWord
	var lastX, lastY float64
	for _, glyph := range page.Content().Text {
		if len(words) == 0 || glyph.X != lastX || glyph.Y != lastY {
			words = append(words, placedWord{
				size: glyph.FontSize,
				x:    glyph.X / pointsPerMM,
				y:    PageHeight - glyph.Y/pointsPerMM,
			})
			lastX, lastY = glyph.X, glyph.Y
		}
		words[len(words)-1].text += glyph.S
	}
	return words
}

var lineOp = regexp.MustCompile(`(?m)^([0-9.]+) ([0-9.]+) m ([0-9.]+) ([0-9.]+) l S$`)

// strokedLines liefert die im Seiteninhalt gezeichneten Strecken in pt.
func strokedLines(t *testing.T, page pdf.Page) [][4]float64 {
	t.Helper()
	stream := page.V.Key("Contents").Reader()
	defer stream.Close()
	content, err := io.ReadAll(stream)
	if err != nil {
		t.Fatalf("Seiteninhalt ist nicht lesbar: %v", err)
	}

	var lines [][4]float64
	for _, match := range lineOp.FindAllStringSubmatch(string(content), -1) {
		var line [4]float64
		for i := range line {
			line[i], err = strconv.ParseFloat(match[i+1], 64)
			if err != nil {
				t.Fatalf("Linienkoordinate %q: %v", match[i+1], err)
			}
		}
		lines = append(lines, line)
	}
	return lines
}

func TestWriteFileExample(t *testing.T) {
	opts := DefaultOptions()
	path := filepath.Join(t.TempDir(), "wortkarten.pdf")

	if err := WriteFile(path, testWords, opts); err != nil {
		t.Fatalf("WriteFile() Fehler: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("PDF wurde nicht erzeugt: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("PDF ist leer")
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Errorf("PDF beginnt mit %q, erwartet %%PDF", data[:min(len(data), 8)])
	}

	r := parsePDF(t, data)
	assertSinglePage(t, r)
	page := r.Page(1)

	t.Run("MediaBox ist DIN A4", func(t *testing.T) {
		want := [4]float64{0, 0, PageWidth * pointsPerMM, PageHeight * pointsPerMM}
		got := mediaBox(t, page)
		for i := range want {
			if math.Abs(got[i]-want[i]) > pdfTolerance {
				t.Errorf("MediaBox = %v, erwartet %.2f", got, want)
				break
			}
		}
	})

	t.Run("Schneidelinien bilden das Raster", func(t *testing.T) {
		lines := strokedLines(t, page)
		if want := (opts.Cols + 1) + (opts.Rows + 1); len(lines) != want {
			t.Fatalf("%d Linien im PDF, erwartet %d", len(lines), want)
		}
		maxX, maxY := PageWidth*pointsPerMM, PageHeight*pointsPerMM
		for _, l := range lines {
			for i, v := range l {
				limit := maxX
				if i%2 == 1 {
					limit = maxY
				}
				if v < 0 || v > limit+pdfTolerance {
					t.Errorf("Linie %v liegt außerhalb der Seite", l)
					break
				}
			}
		}
	})

	t.Run("jedes Wort steht zentriert in seiner Karte", func(t *testing.T) {
		layout, err := NewLayout(opts)
		if err != nil {
			t.Fatal(err)
		}
		doc, err := newDocument()
		if err != nil {
			t.Fatal(err)
		}

		words := placedWords(page)
		if len(words) != len(testWords) {
			t.Fatalf("%d Wörter im PDF, erwartet %d: %+v", len(words), len(testWords), words)
		}

		const tolerance = pdfTolerance / pointsPerMM * 2
		for i, word := range words {
			if word.text != testWords[i] {
				t.Errorf("Karte %d enthält %q, erwartet %q", i, word.text, testWords[i])
				continue
			}

			cell, area := layout.Cell(i), layout.TextArea(i)
			widthPerPt, _ := doc.textSize(word.text)
			width := widthPerPt * word.size
			top := word.y - doc.ascent*word.size/pointsPerMM
			bottom := word.y - doc.descent*word.size/pointsPerMM

			if word.x < area.X-tolerance || word.x+width > area.X+area.Width+tolerance ||
				top < area.Y-tolerance || bottom > area.Y+area.Height+tolerance {
				t.Errorf("%q (%g pt) belegt x %.2f..%.2f, y %.2f..%.2f mm und verlässt die Textfläche %+v",
					word.text, word.size, word.x, word.x+width, top, bottom, area)
			}
			if center := word.x + width/2; math.Abs(center-(cell.X+cell.Width/2)) > tolerance {
				t.Errorf("%q ist horizontal nicht zentriert: Mitte %.3f mm, Kartenmitte %.3f mm",
					word.text, center, cell.X+cell.Width/2)
			}
			if center := (top + bottom) / 2; math.Abs(center-(cell.Y+cell.Height/2)) > tolerance {
				t.Errorf("%q ist vertikal nicht zentriert: Mitte %.3f mm, Kartenmitte %.3f mm",
					word.text, center, cell.Y+cell.Height/2)
			}
		}

		long := words[18]
		if long.size >= opts.FontSize || long.size < opts.MinFontSize {
			t.Errorf("%q steht in %g pt, erwartet eine verkleinerte Schrift", long.text, long.size)
		}
	})
}

func TestRenderAlwaysProducesOnePage(t *testing.T) {
	tests := []struct {
		name string
		opts Options
	}{
		{"Standardlayout voll belegt", DefaultOptions()},
		{"eine einzige Karte", Options{Cols: 1, Rows: 1, FontSize: 72, MinFontSize: 8, Margin: 10, LineWidth: 0.5}},
		{"ohne Rand", Options{Cols: 3, Rows: 5, FontSize: 14, MinFontSize: 8, Margin: 0, LineWidth: 0.3}},
		{"viele kleine Karten", Options{Cols: 8, Rows: 30, FontSize: 10, MinFontSize: 3, Margin: 5, LineWidth: 0.3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			words := make([]string, tt.opts.Cols*tt.opts.Rows)
			for i := range words {
				words[i] = testWords[i%len(testWords)]
			}

			var buf bytes.Buffer
			if err := Render(&buf, words, tt.opts); err != nil {
				t.Fatalf("Render() Fehler: %v", err)
			}

			r := parsePDF(t, buf.Bytes())
			assertSinglePage(t, r)
			if got := len(placedWords(r.Page(1))); got != len(words) {
				t.Errorf("%d Wörter im PDF, erwartet %d", got, len(words))
			}
		})
	}
}

func TestRenderNormalizesDecomposedUmlauts(t *testing.T) {
	var buf bytes.Buffer
	if err := Render(&buf, []string{"A\u0308pfel"}, DefaultOptions()); err != nil {
		t.Fatalf("Render() Fehler: %v", err)
	}

	words := placedWords(parsePDF(t, buf.Bytes()).Page(1))
	if len(words) != 1 || words[0].text != "Äpfel" {
		t.Errorf("PDF enthält %+v, erwartet das Wort %q", words, "Äpfel")
	}
}

func TestWriteFileErrors(t *testing.T) {
	tooMany := make([]string, 29)
	for i := range tooMany {
		tooMany[i] = "Wort"
	}

	tests := []struct {
		name    string
		words   []string
		change  func(*Options)
		wantErr string
	}{
		{
			name:    "mehr Wörter als Karten",
			words:   tooMany,
			wantErr: "CSV enthält 29 Wörter, das Layout 4x7 bietet jedoch nur 28 Karten",
		},
		{
			name:    "Wort passt auch mit Mindestschriftgröße nicht",
			words:   []string{"Haus", "Rindfleischetikettierungsüberwachungsaufgabenübertragungsgesetz"},
			wantErr: "Mindestschriftgröße 8 pt",
		},
		{
			name:    "Zeichen ohne Glyphe",
			words:   []string{"Smiley 😀"},
			wantErr: "nicht darstellen",
		},
		{
			name:    "ungültige Optionen",
			words:   []string{"Haus"},
			change:  func(o *Options) { o.Cols = 0 },
			wantErr: "cols",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := DefaultOptions()
			if tt.change != nil {
				tt.change(&opts)
			}
			path := filepath.Join(t.TempDir(), "karten.pdf")

			err := WriteFile(path, tt.words, opts)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("WriteFile() Fehler = %v, erwartet Text %q", err, tt.wantErr)
			}
			if _, statErr := os.Stat(path); !errors.Is(statErr, fs.ErrNotExist) {
				t.Errorf("trotz Fehler wurde eine Ausgabedatei angelegt (Stat: %v)", statErr)
			}
		})
	}

	t.Run("Ausgabeverzeichnis fehlt", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "fehlt", "karten.pdf")
		err := WriteFile(path, []string{"Haus"}, DefaultOptions())
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("WriteFile() Fehler = %v, erwartet fs.ErrNotExist", err)
		}
	})
}
