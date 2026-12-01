package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/heiko-weber/wortkarten/internal/cards"
)

type config struct {
	input       string
	output      string
	opts        cards.Options
	showVersion bool
}

func newFlagSet(cfg *config) *flag.FlagSet {
	cfg.opts = cards.DefaultOptions()

	fs := flag.NewFlagSet("wortkarten", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&cfg.output, "output", "wortkarten.pdf", "Ausgabe`datei`")
	fs.IntVar(&cfg.opts.Cols, "cols", cfg.opts.Cols, "`Anzahl` der Spalten")
	fs.IntVar(&cfg.opts.Rows, "rows", cfg.opts.Rows, "`Anzahl` der Zeilen")
	fs.Float64Var(&cfg.opts.FontSize, "font-size", cfg.opts.FontSize, "gewünschte Schriftgröße in `pt`")
	fs.Float64Var(&cfg.opts.MinFontSize, "min-font-size", cfg.opts.MinFontSize, "kleinste erlaubte Schriftgröße in `pt`")
	fs.Float64Var(&cfg.opts.Margin, "margin", cfg.opts.Margin, "Seitenrand in `mm`")
	fs.Float64Var(&cfg.opts.LineWidth, "line-width", cfg.opts.LineWidth, "Stärke der Schneidelinien in `mm`")
	fs.BoolVar(&cfg.showVersion, "version", false, "Version ausgeben und beenden")
	return fs
}

// parseArgs wertet die Kommandozeile aus. Optionen dürfen vor und nach der
// CSV-Datei stehen. Bei --help ist der Fehler flag.ErrHelp.
func parseArgs(args []string) (config, error) {
	var cfg config
	fs := newFlagSet(&cfg)

	var positional []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return cfg, err
		}
		rest := fs.Args()
		if len(rest) == 0 {
			break
		}
		if parsed := len(args) - len(rest); parsed > 0 && args[parsed-1] == "--" {
			positional = append(positional, rest...)
			break
		}
		positional = append(positional, rest[0])
		args = rest[1:]
	}

	if cfg.showVersion {
		return cfg, nil
	}

	switch len(positional) {
	case 0:
		return cfg, errors.New("es wurde keine CSV-Datei angegeben")
	case 1:
		cfg.input = positional[0]
	default:
		return cfg, fmt.Errorf("es wird genau eine CSV-Datei erwartet, angegeben wurden %d: %q", len(positional), positional)
	}

	if cfg.output == "" {
		return cfg, errors.New("--output darf nicht leer sein")
	}
	if _, err := cards.NewLayout(cfg.opts); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `Verwendung:
  wortkarten [Optionen] <csv-datei>
  wortkarten --version
  wortkarten --help

Liest das erste Feld jeder Zeile der CSV-Datei als Wort und erzeugt daraus
druckbare, gleich große Wortkarten auf genau einer DIN-A4-Seite.

Optionen:
`)

	var cfg config
	newFlagSet(&cfg).VisitAll(func(f *flag.Flag) {
		name, usage := flag.UnquoteUsage(f)
		option := "--" + f.Name
		if name != "" {
			option += " <" + name + ">"
			usage += " (Standard: " + f.DefValue + ")"
		}
		fmt.Fprintf(w, "  %-22s %s\n", option, usage)
	})
	fmt.Fprintf(w, "  %-22s %s\n", "--help", "Hilfe ausgeben und beenden")
}
