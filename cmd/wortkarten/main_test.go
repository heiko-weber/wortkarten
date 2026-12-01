package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type result struct {
	code           int
	stdout, stderr string
}

func runCLI(args ...string) result {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return result{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

// writeCSV legt eine CSV-Datei mit den Wörtern an und liefert ihren Pfad sowie
// einen Ausgabepfad im selben temporären Verzeichnis.
func writeCSV(t *testing.T, words ...string) (csvPath, pdfPath string) {
	t.Helper()
	dir := t.TempDir()
	csvPath = filepath.Join(dir, "woerter.csv")
	if err := os.WriteFile(csvPath, []byte(strings.Join(words, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return csvPath, filepath.Join(dir, "karten.pdf")
}

func assertNoFile(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("%s sollte nicht existieren (Stat: %v)", path, err)
	}
}

func TestHelp(t *testing.T) {
	for _, arg := range []string{"--help", "-help", "-h"} {
		res := runCLI(arg)
		if res.code != exitOK {
			t.Errorf("%s: Exitcode %d, erwartet 0", arg, res.code)
		}
		if res.stderr != "" {
			t.Errorf("%s: stderr = %q, erwartet leer", arg, res.stderr)
		}
		for _, want := range []string{
			"wortkarten [Optionen] <csv-datei>",
			"--output", "--cols", "--rows", "--font-size", "--min-font-size",
			"--margin", "--line-width", "--version", "--help",
			"(Standard: wortkarten.pdf)", "(Standard: 0.4)",
		} {
			if !strings.Contains(res.stdout, want) {
				t.Errorf("%s: Hilfe enthält %q nicht:\n%s", arg, want, res.stdout)
			}
		}
	}
}

func TestVersion(t *testing.T) {
	t.Run("Development-Build", func(t *testing.T) {
		res := runCLI("--version")
		if res.code != exitOK || res.stdout != "wortkarten development\n" || res.stderr != "" {
			t.Errorf("--version = %+v, erwartet Exitcode 0 und \"wortkarten development\" auf stdout", res)
		}
	})

	t.Run("injizierte Version", func(t *testing.T) {
		old := version
		version = "v1.2.0"
		t.Cleanup(func() { version = old })

		res := runCLI("--version")
		if res.code != exitOK || res.stdout != "wortkarten v1.2.0\n" || res.stderr != "" {
			t.Errorf("--version = %+v, erwartet Exitcode 0 und \"wortkarten v1.2.0\" auf stdout", res)
		}
	})
}

func TestUsageErrors(t *testing.T) {
	csvPath, pdfPath := writeCSV(t, "Haus")

	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"keine CSV-Datei", nil, "keine CSV-Datei"},
		{"nur Optionen", []string{"--cols", "3"}, "keine CSV-Datei"},
		{"zwei CSV-Dateien", []string{csvPath, csvPath}, "genau eine CSV-Datei"},
		{"unbekannte Option", []string{"--farbe", "rot", csvPath}, "-farbe"},
		{"unbekannte Option nach der Datei", []string{csvPath, "--farbe"}, "-farbe"},
		{"Option ohne Wert", []string{csvPath, "--cols"}, "-cols"},
		{"Spaltenzahl ist keine Zahl", []string{"--cols", "vier", csvPath}, "-cols"},
		{"Spaltenzahl null", []string{"--cols", "0", csvPath}, "cols"},
		{"Zeilenzahl negativ", []string{"--rows", "-1", csvPath}, "rows"},
		{"Schriftgröße null", []string{"--font-size", "0", csvPath}, "font-size"},
		{"Schriftgröße NaN", []string{"--font-size", "NaN", csvPath}, "font-size"},
		{"Mindestgröße über Schriftgröße", []string{"--min-font-size", "20", csvPath}, "min-font-size"},
		{"Rand zu groß", []string{"--margin", "150", csvPath}, "margin"},
		{"Linienstärke null", []string{"--line-width", "0", csvPath}, "line-width"},
		{"leerer Ausgabepfad", []string{"--output", "", csvPath}, "--output"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := runCLI(append([]string{"--output", pdfPath}, tt.args...)...)
			if res.code != exitUsage {
				t.Errorf("Exitcode %d, erwartet %d", res.code, exitUsage)
			}
			if res.stdout != "" {
				t.Errorf("stdout = %q, erwartet leer", res.stdout)
			}
			if !strings.Contains(res.stderr, tt.wantErr) {
				t.Errorf("stderr enthält %q nicht:\n%s", tt.wantErr, res.stderr)
			}
			if !strings.Contains(res.stderr, "Verwendung:") {
				t.Errorf("stderr enthält keine Usage:\n%s", res.stderr)
			}
			assertNoFile(t, pdfPath)
		})
	}
}

func TestGenerate(t *testing.T) {
	tests := []struct {
		name string
		args func(csvPath, pdfPath string) []string
	}{
		{"Optionen vor der Datei", func(c, p string) []string { return []string{"--output", p, "--cols", "2", "--rows", "2", c} }},
		{"Optionen nach der Datei", func(c, p string) []string { return []string{c, "--output", p, "--cols", "2", "--rows", "2"} }},
		{"Optionen mit einem Bindestrich", func(c, p string) []string { return []string{"-output=" + p, "-cols=2", "-rows=2", c} }},
		{"Datei nach --", func(c, p string) []string { return []string{"--output", p, "--cols", "2", "--rows", "2", "--", c} }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			csvPath, pdfPath := writeCSV(t, "Äpfel", "Straße", "Übung")

			res := runCLI(tt.args(csvPath, pdfPath)...)
			if res.code != exitOK || res.stderr != "" {
				t.Fatalf("Exitcode %d, stderr %q; erwartet Erfolg", res.code, res.stderr)
			}
			if want := "3 Wörter auf 4 Karten (2x2)"; !strings.Contains(res.stdout, want) {
				t.Errorf("stdout = %q, erwartet Text %q", res.stdout, want)
			}

			data, err := os.ReadFile(pdfPath)
			if err != nil {
				t.Fatalf("PDF wurde nicht erzeugt: %v", err)
			}
			if !bytes.HasPrefix(data, []byte("%PDF")) {
				t.Errorf("Ausgabedatei beginnt nicht mit %%PDF")
			}
		})
	}
}

func TestDefaultOutputInWorkingDirectory(t *testing.T) {
	csvPath, _ := writeCSV(t, "Haus")
	dir := t.TempDir()
	t.Chdir(dir)

	if res := runCLI(csvPath); res.code != exitOK {
		t.Fatalf("Exitcode %d, stderr %q; erwartet Erfolg", res.code, res.stderr)
	}
	if info, err := os.Stat(filepath.Join(dir, "wortkarten.pdf")); err != nil || info.Size() == 0 {
		t.Errorf("wortkarten.pdf fehlt im Arbeitsverzeichnis oder ist leer (Stat: %v)", err)
	}
}

func TestProcessingErrors(t *testing.T) {
	tooMany := make([]string, 29)
	for i := range tooMany {
		tooMany[i] = "Wort"
	}

	tests := []struct {
		name    string
		words   []string
		wantErr string
	}{
		{"mehr Wörter als Karten", tooMany, "CSV enthält 29 Wörter, das Layout 4x7 bietet jedoch nur 28 Karten"},
		{"keine Wörter", []string{"", "  "}, "CSV enthält keine Wörter"},
		{"ungültige CSV-Syntax", []string{`"offen`}, "ungültige CSV-Syntax"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			csvPath, pdfPath := writeCSV(t, tt.words...)

			res := runCLI("--output", pdfPath, csvPath)
			if res.code != exitFailure {
				t.Errorf("Exitcode %d, erwartet %d", res.code, exitFailure)
			}
			if res.stdout != "" {
				t.Errorf("stdout = %q, erwartet leer", res.stdout)
			}
			if !strings.Contains(res.stderr, tt.wantErr) {
				t.Errorf("stderr = %q, erwartet Text %q", res.stderr, tt.wantErr)
			}
			assertNoFile(t, pdfPath)
		})
	}

	t.Run("CSV-Datei fehlt", func(t *testing.T) {
		dir := t.TempDir()
		pdfPath := filepath.Join(dir, "karten.pdf")

		res := runCLI("--output", pdfPath, filepath.Join(dir, "fehlt.csv"))
		if res.code != exitFailure || !strings.Contains(res.stderr, "fehlt.csv") {
			t.Errorf("Ergebnis = %+v, erwartet Exitcode 1 und den Dateinamen in stderr", res)
		}
		assertNoFile(t, pdfPath)
	})

	t.Run("Ausgabe kann nicht geschrieben werden", func(t *testing.T) {
		csvPath, _ := writeCSV(t, "Haus")

		res := runCLI("--output", filepath.Join(t.TempDir(), "fehlt", "karten.pdf"), csvPath)
		if res.code != exitFailure || !strings.Contains(res.stderr, "Ausgabedatei kann nicht geschrieben werden") {
			t.Errorf("Ergebnis = %+v, erwartet Exitcode 1 und einen Schreibfehler", res)
		}
	})
}

func TestInputAndOutputMustDiffer(t *testing.T) {
	csvPath, _ := writeCSV(t, "Haus", "Maus")
	want, err := os.ReadFile(csvPath)
	if err != nil {
		t.Fatal(err)
	}

	link := filepath.Join(t.TempDir(), "verweis.pdf")
	if err := os.Symlink(csvPath, link); err != nil {
		t.Skipf("symbolische Links sind nicht verfügbar: %v", err)
	}

	for _, output := range []string{csvPath, link} {
		res := runCLI("--output", output, csvPath)
		if res.code != exitFailure || !strings.Contains(res.stderr, "dieselbe Datei") {
			t.Errorf("--output %s: Ergebnis = %+v, erwartet Exitcode 1 und einen Hinweis auf dieselbe Datei", output, res)
		}
	}

	got, err := os.ReadFile(csvPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("CSV-Datei wurde überschrieben: %q", got)
	}
}
