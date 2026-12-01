// Package input liest die Wortliste aus einer CSV-Datei.
package input

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

// ErrNoWords meldet eine Eingabe, die kein einziges Wort enthält.
var ErrNoWords = errors.New("CSV enthält keine Wörter")

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// ReadFile liest die Wörter aus der CSV-Datei path.
func ReadFile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("CSV-Datei kann nicht geöffnet werden: %w", err)
	}
	defer f.Close()

	words, err := Read(f)
	if err != nil {
		return nil, fmt.Errorf("CSV-Datei %q: %w", path, err)
	}
	return words, nil
}

// Read liefert das erste Feld jeder CSV-Zeile als Wort, in der Reihenfolge
// der Eingabe. Umgebende Leerzeichen werden entfernt, leere Zeilen und leere
// erste Felder übersprungen. Ein UTF-8-BOM am Anfang wird ignoriert.
func Read(r io.Reader) ([]string, error) {
	br := bufio.NewReader(r)
	if head, err := br.Peek(len(utf8BOM)); err == nil && bytes.Equal(head, utf8BOM) {
		if _, err := br.Discard(len(utf8BOM)); err != nil {
			return nil, fmt.Errorf("Lesefehler: %w", err)
		}
	}

	cr := csv.NewReader(br)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	cr.ReuseRecord = true

	var words []string
	for {
		record, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			var parseErr *csv.ParseError
			if errors.As(err, &parseErr) {
				return nil, fmt.Errorf("ungültige CSV-Syntax: %w", err)
			}
			return nil, fmt.Errorf("Lesefehler: %w", err)
		}

		word := strings.TrimSpace(record[0])
		if word == "" {
			continue
		}
		if !utf8.ValidString(word) {
			line, _ := cr.FieldPos(0)
			return nil, fmt.Errorf("Zeile %d ist nicht als UTF-8 kodiert", line)
		}
		words = append(words, word)
	}

	if len(words) == 0 {
		return nil, ErrNoWords
	}
	return words, nil
}
