// Package assets enthält die in das Binary eingebetteten Ressourcen.
package assets

import _ "embed"

// DejaVuSansBold ist die TrueType-Schrift DejaVu Sans Bold.
// Lizenz: fonts/LICENSE-DejaVu.txt.
//
//go:embed fonts/DejaVuSans-Bold.ttf
var DejaVuSansBold []byte
