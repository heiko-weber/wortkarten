package input

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRead(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "ein Wort pro Zeile",
			input: "Ameise\nBlume\nComputer\n",
			want:  []string{"Ameise", "Blume", "Computer"},
		},
		{
			name:  "ohne abschließenden Zeilenumbruch",
			input: "Ameise\nBlume",
			want:  []string{"Ameise", "Blume"},
		},
		{
			name:  "Leerzeilen und leere erste Felder",
			input: "Ameise\n\n   \n,ignoriert\n\"\",ignoriert\nBlume\n\n",
			want:  []string{"Ameise", "Blume"},
		},
		{
			name:  "umgebende Leerzeichen",
			input: "  Ameise \n\tBlume\t\n\" Computer \"\n",
			want:  []string{"Ameise", "Blume", "Computer"},
		},
		{
			name:  "Umlaute und ß",
			input: "Äpfel\nÖl\nÜbung\nbäh\nschön\nfür\nStraße\n",
			want:  []string{"Äpfel", "Öl", "Übung", "bäh", "schön", "für", "Straße"},
		},
		{
			name:  "UTF-8-BOM am Dateianfang",
			input: "\uFEFFÄpfel\nBlume\n",
			want:  []string{"Äpfel", "Blume"},
		},
		{
			name:  "nur das erste Feld zählt",
			input: "Ameise,Tier\nBlume,Pflanze,rot\n",
			want:  []string{"Ameise", "Blume"},
		},
		{
			name:  "Reihenfolge und Duplikate bleiben erhalten",
			input: "Zebra\nAmeise\nZebra\n",
			want:  []string{"Zebra", "Ameise", "Zebra"},
		},
		{
			name:  "Kopfzeile wird nicht entfernt",
			input: "Wort\nAmeise\n",
			want:  []string{"Wort", "Ameise"},
		},
		{
			name:  "Windows-Zeilenenden",
			input: "Ameise\r\nBlume\r\n",
			want:  []string{"Ameise", "Blume"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Read(strings.NewReader(tt.input))
			if err != nil {
				t.Fatalf("Read() Fehler: %v", err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("Read() = %q, erwartet %q", got, tt.want)
			}
		})
	}
}

func TestReadErrors(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{name: "leere Eingabe", input: "", wantErr: "keine Wörter"},
		{name: "nur Leerzeilen", input: "\n  \n\n", wantErr: "keine Wörter"},
		{name: "nur BOM", input: "\uFEFF", wantErr: "keine Wörter"},
		{name: "offenes Anführungszeichen", input: "Ameise\n\"Blume\n", wantErr: "ungültige CSV-Syntax"},
		{name: "Anführungszeichen im Feld", input: "Ameise\nBlu\"me\n", wantErr: "ungültige CSV-Syntax"},
		{name: "kein UTF-8", input: "Ameise\nB\xe4r\n", wantErr: "Zeile 2 ist nicht als UTF-8 kodiert"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Read(strings.NewReader(tt.input))
			if err == nil {
				t.Fatalf("Read() = %q, erwartet Fehler mit %q", got, tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Read() Fehler = %q, erwartet Text %q", err, tt.wantErr)
			}
		})
	}
}

func TestReadEmptyIsErrNoWords(t *testing.T) {
	if _, err := Read(strings.NewReader("")); !errors.Is(err, ErrNoWords) {
		t.Errorf("Read() Fehler = %v, erwartet ErrNoWords", err)
	}
}

func TestReadFileExample(t *testing.T) {
	words, err := ReadFile(filepath.Join("..", "..", "examples", "woerter.csv"))
	if err != nil {
		t.Fatalf("ReadFile() Fehler: %v", err)
	}
	if len(words) != 26 {
		t.Errorf("ReadFile() lieferte %d Wörter, erwartet 26: %q", len(words), words)
	}
	if words[0] != "Ameise" || words[25] != "Zitrone" {
		t.Errorf("erstes/letztes Wort = %q/%q, erwartet Ameise/Zitrone", words[0], words[25])
	}
}

func TestReadFileErrors(t *testing.T) {
	dir := t.TempDir()

	empty := filepath.Join(dir, "leer.csv")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("nicht vorhandene Datei", func(t *testing.T) {
		_, err := ReadFile(filepath.Join(dir, "fehlt.csv"))
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("ReadFile() Fehler = %v, erwartet fs.ErrNotExist", err)
		}
	})

	t.Run("leere Datei", func(t *testing.T) {
		_, err := ReadFile(empty)
		if !errors.Is(err, ErrNoWords) {
			t.Errorf("ReadFile() Fehler = %v, erwartet ErrNoWords", err)
		}
		if err != nil && !strings.Contains(err.Error(), "leer.csv") {
			t.Errorf("ReadFile() Fehler %q nennt die Datei nicht", err)
		}
	})

	t.Run("Verzeichnis statt Datei", func(t *testing.T) {
		if _, err := ReadFile(dir); err == nil {
			t.Error("ReadFile() auf ein Verzeichnis lieferte keinen Fehler")
		}
	})
}
