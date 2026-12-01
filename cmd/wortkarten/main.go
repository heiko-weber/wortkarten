// Kommando wortkarten erzeugt aus einer CSV-Wortliste druckbare Wortkarten
// auf genau einer DIN-A4-Seite.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/heiko-weber/wortkarten/internal/cards"
	"github.com/heiko-weber/wortkarten/internal/input"
)

// version wird bei Release-Builds per -ldflags "-X main.version=..." gesetzt.
var version = "development"

const (
	exitOK      = 0
	exitFailure = 1
	exitUsage   = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	cfg, err := parseArgs(args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		printUsage(stdout)
		return exitOK
	case err != nil:
		fmt.Fprintf(stderr, "wortkarten: %v\n\n", err)
		printUsage(stderr)
		return exitUsage
	}

	if cfg.showVersion {
		fmt.Fprintf(stdout, "wortkarten %s\n", version)
		return exitOK
	}

	if err := generate(cfg, stdout); err != nil {
		fmt.Fprintf(stderr, "wortkarten: Fehler: %v\n", err)
		return exitFailure
	}
	return exitOK
}

func generate(cfg config, stdout io.Writer) error {
	if sameFile(cfg.input, cfg.output) {
		return fmt.Errorf("Eingabe- und Ausgabepfad bezeichnen dieselbe Datei: %s", cfg.input)
	}

	words, err := input.ReadFile(cfg.input)
	if err != nil {
		return err
	}
	if err := cards.WriteFile(cfg.output, words, cfg.opts); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "%s: %d Wörter auf %d Karten (%dx%d), eine Seite DIN A4\n",
		cfg.output, len(words), cfg.opts.Cols*cfg.opts.Rows, cfg.opts.Cols, cfg.opts.Rows)
	return nil
}

func sameFile(a, b string) bool {
	infoA, errA := os.Stat(a)
	infoB, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(infoA, infoB)
}
