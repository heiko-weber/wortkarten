# Copilot Instructions: Wortkarten

## 1. Auftrag und Prioritäten

Implementiere und pflege eine Go-CLI namens `wortkarten`. Sie liest eine CSV-Datei mit Wörtern und erzeugt daraus druckbare, gleich große Wortkarten auf **genau einer DIN-A4-Seite**.

Prioritäten, in dieser Reihenfolge:

1. Das PDF enthält exakt eine Seite im Format DIN A4.
2. Keine Karte liegt außerhalb des druckbaren Bereichs.
3. Alle Karten sind gleich groß und besitzen Schneidelinien.
4. UTF-8, insbesondere `ä`, `ö`, `ü`, `Ä`, `Ö`, `Ü` und `ß`, wird korrekt dargestellt.
5. Fehler werden verständlich gemeldet; Eingaben werden niemals stillschweigend verworfen.
6. Build, Test und Beispielerzeugung funktionieren lokal ausschließlich mit Docker.
7. CI und Release-Builds sind reproduzierbar.

Wenn Anforderungen kollidieren, gilt diese Prioritätenliste. Ändere zentrale Anforderungen nicht eigenmächtig.

## 2. Technische Leitplanken

- Sprache: Go, mit Go Modules.
- PDF-Bibliothek: `github.com/phpdave11/gofpdf`.
- Keine Laufzeitabhängigkeit von Python, LibreOffice, Asciidoctor, Browsern, Cloud-Diensten oder externen Programmen.
- `CGO_ENABLED=0` muss unterstützt werden.
- Das Ergebnis ist ein einzelnes ausführbares Binary.
- Verwende idiomatisches Go, kleine Funktionen, explizite Fehler und testbare Packages.
- Führe keine Netzwerkzugriffe aus der Anwendung aus.
- Führe keine Shell-Kommandos aus der Anwendung aus.

Die in `go.mod` festgelegte Go-Version ist maßgeblich. Dockerfile und GitHub Actions müssen dazu passen.

## 3. Erwartete Repository-Struktur

```text
.
├── cmd/wortkarten/
│   ├── main.go
│   └── main_test.go
├── internal/
│   ├── input/
│   │   ├── csv.go
│   │   └── csv_test.go
│   └── cards/
│       ├── layout.go
│       ├── layout_test.go
│       ├── pdf.go
│       └── pdf_test.go
├── assets/
│   └── fonts/
│       └── DejaVuSans-Bold.ttf
├── examples/
│   └── woerter.csv
├── .github/workflows/
│   ├── ci.yml
│   └── release.yml
├── .dockerignore
├── Dockerfile
├── Makefile
├── README.md
├── go.mod
└── go.sum
```

Abweichungen sind erlaubt, wenn sie die Trennung von CLI, CSV-Eingabe, Layoutberechnung und PDF-Erzeugung verbessern. Halte `main.go` klein.

## 4. CLI-Vertrag

Unterstütze:

```text
wortkarten [Optionen] <csv-datei>
wortkarten --version
wortkarten --help
```

Optionen:

| Option | Standard | Bedeutung |
|---|---:|---|
| `--output` | `wortkarten.pdf` | Ausgabedatei |
| `--cols` | `4` | Spaltenzahl |
| `--rows` | `7` | Zeilenzahl |
| `--font-size` | `14` | gewünschte Schriftgröße in pt |
| `--min-font-size` | `8` | kleinste erlaubte Schriftgröße in pt |
| `--margin` | `5` | Seitenrand in mm |
| `--line-width` | `0.4` | Stärke der Schneidelinien in mm |
| `--version` | | Version ausgeben und beenden |
| `--help` | | Hilfe ausgeben und beenden |

Beispiele:

```bash
wortkarten examples/woerter.csv
wortkarten --output karten.pdf --cols 4 --rows 7 examples/woerter.csv
wortkarten --version
```

Anforderungen:

- Genau eine Positionsangabe für die CSV-Datei.
- `--version` und `--help` benötigen keine CSV-Datei und erzeugen kein PDF.
- Fehler und Usage bei Fehleingaben gehen nach `stderr`.
- Normale Ausgabe geht nach `stdout`.
- Exitcode `0` bei Erfolg, `2` bei CLI-Bedienfehlern und `1` bei Verarbeitungsfehlern.
- Die CLI-Logik soll über eine testbare Funktion wie `run(args []string, stdout, stderr io.Writer) int` erreichbar sein.

## 5. Versionsanzeige

Definiere im Package `main`:

```go
var version = "development"
```

Ausgabe eines lokalen Builds:

```text
wortkarten development
```

Release-Builds injizieren den Git-Tag:

```bash
go build -ldflags="-s -w -X main.version=${VERSION}" ./cmd/wortkarten
```

Für Tag `v1.2.0` muss `wortkarten --version` exakt `wortkarten v1.2.0` ausgeben.

## 6. CSV-Eingabe

- Lies mit `encoding/csv`.
- Verwende das erste Feld jeder Datenzeile als Wort.
- Entferne umgebende Leerzeichen mit `strings.TrimSpace`.
- Ignoriere vollständig leere Zeilen und leere erste Felder.
- Unterstütze UTF-8 ohne BOM sowie UTF-8 mit BOM am Dateianfang.
- Behalte die Reihenfolge der Wörter bei.
- Doppelte Wörter sind zulässig.
- Eine Kopfzeile wird nicht automatisch erkannt oder entfernt.
- Eine leere Eingabe ist ein Fehler.
- Mehr Wörter als `cols * rows` sind ein Fehler. Erzeuge niemals automatisch eine zweite Seite und schneide keine Wörter ab.

Beispiel für einen Kapazitätsfehler:

```text
CSV enthält 29 Wörter, das Layout 4x7 bietet jedoch nur 28 Karten
```

## 7. Layout und PDF-Erzeugung

### Seite

- DIN A4, Hochformat, exakt `210 mm x 297 mm`.
- Standardrand: `5 mm`.
- Das PDF enthält immer exakt eine Seite.
- Zeichne direkt mit absoluten PDF-Koordinaten. Verwende keine Auto-Layout-Funktion, die Seitenumbrüche erzeugen kann.

### Berechnung

```text
usableWidth  = 210 mm - 2 * margin
usableHeight = 297 mm - 2 * margin
cellWidth    = usableWidth / cols
cellHeight   = usableHeight / rows
capacity     = cols * rows
```

Für `margin=5`, `cols=4`, `rows=7` gelten:

```text
usableWidth  = 200 mm
usableHeight = 287 mm
cellWidth    = 50 mm
cellHeight   = 41 mm
capacity     = 28
```

Validiere vor der PDF-Erzeugung:

- `cols > 0`
- `rows > 0`
- `font-size > 0`
- `min-font-size > 0`
- `min-font-size <= font-size`
- `margin >= 0`
- `line-width > 0`
- Nutzbreite und Nutzhöhe sind positiv.
- Jede Zelle bietet nach einem internen Textabstand von mindestens `2 mm` positive Textfläche.

### Schneidelinien

- Zeichne ein zusammenhängendes schwarzes Raster.
- Zeichne die Außenkontur und jede innere horizontale bzw. vertikale Linie genau einmal.
- Standardlinienbreite: `0.4 mm`.
- Alle Kacheln sind geometrisch gleich groß, einschließlich leerer Kacheln.

### Text

- Horizontal und vertikal zentriert.
- Verwende eine eingebettete freie TrueType-Schrift, vorzugsweise `DejaVu Sans Bold`.
- Bette die Fontdatei mit `//go:embed` in das Binary ein. Zur Laufzeit darf keine externe Fontdatei erforderlich sein.
- Beginne mit `--font-size` und verkleinere bei Bedarf schrittweise bis `--min-font-size`.
- Berechne die tatsächliche Textbreite mit der PDF-Bibliothek.
- Berücksichtige links und rechts jeweils mindestens `2 mm` Innenabstand.
- Passt ein Wort selbst mit der Mindestschriftgröße nicht, brich mit einer klaren Fehlermeldung ab. Kein automatischer Zeilenumbruch in der ersten Version.
- Zeichne niemals Text außerhalb einer Zelle.

## 8. Fehlerbehandlung

Melde mindestens folgende Fehler verständlich und mit Kontext:

- CSV-Datei fehlt, ist nicht lesbar oder syntaktisch ungültig.
- CSV enthält keine Wörter.
- Kapazität des Rasters ist überschritten.
- Numerische CLI-Option ist ungültig.
- Seitenrand oder Textabstand lässt keine nutzbare Fläche übrig.
- Wort passt auch bei Mindestschriftgröße nicht.
- Ausgabedatei kann nicht angelegt oder geschrieben werden.
- Eingabe- und Ausgabepfad bezeichnen dieselbe Datei.

Keine Panics für erwartbare Benutzerfehler. Fehlerketten mit `%w` erhalten. CSV-Inhalte niemals als Formatstring oder Code interpretieren.

## 9. Tests

Verwende bevorzugt tabellengesteuerte Tests und `t.TempDir()`.

### CLI

Teste:

- `--help` ohne CSV, Exitcode `0`.
- `--version` ohne CSV, Exitcode `0`, Ausgabe auf `stdout`, leeres `stderr`.
- fehlende CSV, zu viele Positionsargumente und unbekannte Optionen.
- Development- und injizierbare Testversion.

### CSV

Teste:

- 26 Wörter.
- Leerzeilen und leere erste Felder.
- Whitespace-Bereinigung.
- UTF-8 mit Umlauten und `ß`.
- UTF-8-BOM.
- ungültige CSV-Syntax.
- nicht vorhandene Datei.
- leere Datei.

### Layout

Teste mit Toleranz für Gleitkommazahlen:

- A4-Abmessungen.
- Standardlayout `4x7` mit `50 mm x 41 mm` pro Zelle.
- Kapazität `28`.
- ungültige Zeilen, Spalten, Ränder und Schriftgrößen.
- alle Rechtecke liegen innerhalb des Seitenbereichs.

### Textanpassung

Teste:

- kurzes Wort bleibt bei gewünschter Schriftgröße.
- langes Wort wird verkleinert.
- nicht darstellbares Wort erzeugt einen Fehler.
- Umlaute werden akzeptiert.

### PDF-Integration

Erzeuge ein PDF mit 26 Wörtern und prüfe:

- Datei existiert und ist nicht leer.
- Header beginnt mit `%PDF`.
- PDF enthält genau eine Seite.
- MediaBox entspricht DIN A4.
- erwartete Wörter sind im PDF vorhanden oder über eine geeignete PDF-Prüfung nachweisbar.

Verlasse dich bei der Seitenzahl nicht ausschließlich auf eine rohe Suche nach `/Type /Page`. Verwende nach Möglichkeit einen Go-PDF-Parser als reine Testabhängigkeit oder eine strukturelle Prüfung der erzeugten PDF-Daten.

## 10. Docker als primärer lokaler Entwicklungsweg

Auf dem Host wird keine Go-Installation vorausgesetzt. Erforderlich sind nur Docker und optional GNU Make.

### Dockerfile

Erstelle einen Multi-Stage-Build mit den Stages `dev`, `builder` und `runtime`:

- `dev`: offizielle `golang:<Version>-bookworm`-Basis und Arbeitsverzeichnis `/workspace`.
- `builder`: lädt Module gecacht, kompiliert mit `CGO_ENABLED=0`, `-trimpath` und Versionsinjektion.
- `runtime`: `gcr.io/distroless/static-debian12:nonroot` oder ein gleichwertiges unprivilegiertes Minimalimage.
- `ARG VERSION=development`.
- Keine Build-Werkzeuge oder Quelldateien im Runtime-Image.
- Entrypoint ist `/usr/local/bin/wortkarten`.

Das Image muss mit beliebiger numerischer UID funktionieren und darf kein beschreibbares `$HOME` voraussetzen.

Unterstützte Befehle:

```bash
docker build -t wortkarten .
docker run --rm wortkarten --version

docker run --rm \
  --user "$(id -u):$(id -g)" \
  -v "$PWD:/data" \
  -w /data \
  wortkarten examples/woerter.csv --output wortkarten.pdf
```

### `.dockerignore`

Ignoriere mindestens:

```text
.git
.github
dist
*.pdf
*.log
.DS_Store
```

`examples/` und eingebettete Font-Assets dürfen nicht ignoriert werden.

### Makefile

Das Makefile ist die kurze lokale Schnittstelle und muss mindestens bieten:

```text
make fmt
make test
make vet
make check
make build
make example
make clean
```

Alle Go-Kommandos laufen im `dev`-Container. Schreibende Kommandos und die Beispielerzeugung verwenden unter Linux die Host-UID und Host-GID, damit keine Root-Dateien entstehen.

`make check` führt mindestens Formatprüfung, `go vet ./...` und `go test ./...` aus. Die Formatprüfung darf Dateien nicht verändern; `make fmt` darf sie ändern.

## 11. GitHub Actions CI

Erstelle `.github/workflows/ci.yml` mit:

- Trigger: Push auf `main`, Pull Request gegen `main`, `workflow_dispatch`.
- Minimale Berechtigungen: `contents: read`.
- Concurrency-Gruppe mit Abbruch älterer Läufe desselben Branches oder Pull Requests.
- Go-Version aus `go.mod` über `actions/setup-go`.
- Gepinnte Major-Versionen: `actions/checkout@v4`, `actions/setup-go@v5`, `actions/upload-artifact@v4`.

Jobs:

1. `quality`
   - `go mod download`
   - `go mod verify`
   - prüfen, dass `go mod tidy` keine Änderungen erzeugt
   - `gofmt -l` muss leer sein
   - `go vet ./...`
   - `go test -race ./...`
   - Build von `./cmd/wortkarten`
   - Beispiel-PDF erzeugen und prüfen
   - Binary und Beispiel-PDF als Artefakt hochladen

2. `docker`
   - Runtime-Image bauen
   - `--version` prüfen
   - mit gemountetem Repository ein Beispiel-PDF als Host-UID erzeugen
   - PDF-Header und Dateigröße prüfen

Reduziere Doppelarbeit: Ein separates `go test ./...` ist nicht nötig, wenn `go test -race ./...` alle Tests zuverlässig ausführt.

## 12. Release-Pipeline

Erstelle `.github/workflows/release.yml`.

Trigger:

```yaml
on:
  push:
    tags:
      - 'v[0-9]+.[0-9]+.[0-9]+'
```

Validiere zusätzlich im Workflow, dass `GITHUB_REF_NAME` exakt Semantic Versioning in der Form `vMAJOR.MINOR.PATCH` erfüllt. Erzeuge keinen Release für andere Tags.

Berechtigungen:

```yaml
permissions:
  contents: write
```

Vor dem Release:

- Formatprüfung
- `go vet ./...`
- `go test -race ./...`

Build-Matrix:

| GOOS | GOARCH | Datei |
|---|---|---|
| linux | amd64 | `wortkarten-linux-amd64` |
| linux | arm64 | `wortkarten-linux-arm64` |
| windows | amd64 | `wortkarten-windows-amd64.exe` |
| darwin | amd64 | `wortkarten-darwin-amd64` |
| darwin | arm64 | `wortkarten-darwin-arm64` |

Für alle Builds:

```text
CGO_ENABLED=0
go build -trimpath -ldflags="-s -w -X main.version=${GITHUB_REF_NAME}"
```

Prüfe beim Linux-amd64-Binary, dass `--version` exakt den Tag ausgibt. Erzeuge `SHA256SUMS` mit stabiler, alphabetischer Dateireihenfolge. Veröffentliche alle fünf Binaries und `SHA256SUMS` in einem GitHub Release mit automatisch erzeugten Release Notes.

Die Release-Pipeline bleibt von der CI-Pipeline getrennt.

## 13. README

Dokumentiere:

- Zweck und Screenshot oder Beispiel des Layouts.
- CSV-Format und die Regel „erstes Feld pro Zeile“.
- CLI-Optionen und Beispiele.
- primären Docker-/Make-Workflow ohne lokale Go-Installation.
- direkten Go-Build als sekundären Weg.
- Erzeugung eines Beispiel-PDFs.
- Release-Downloads für Linux, Windows und macOS.
- Prüfung mit `SHA256SUMS`.
- Versionierung über Semantic Versioning.
- bekannte Grenze: einseitiges PDF und maximale Kapazität `cols * rows`.

## 14. Arbeitsweise des Coding-Agenten

1. Untersuche zuerst den vorhandenen Repository-Zustand und erhalte funktionierende Teile.
2. Erstelle keine zweite konkurrierende Implementierung derselben Funktion.
3. Implementiere in kleinen, nachvollziehbaren Schritten.
4. Ergänze oder aktualisiere Tests zusammen mit jeder Verhaltensänderung.
5. Verwende keine Platzhalter, Pseudocode-Fragmente oder auskommentierten Restcode im finalen Stand.
6. Aktualisiere README, Dockerfile, Makefile und Workflows, wenn sich CLI oder Build ändern.
7. Führe vor Abschluss über Docker mindestens aus:

```bash
make fmt
make check
make build
make example
```

8. Prüfe danach:
   - `wortkarten.pdf` ist vorhanden und nicht leer.
   - es ist eine DIN-A4-Seite.
   - das Raster bleibt innerhalb der Seite.
   - Umlaute und `ß` werden korrekt dargestellt.
   - die erzeugte Datei gehört auf Linux nicht Root.
9. Berichte am Ende knapp: geänderte Dateien, ausgeführte Prüfungen und verbleibende bekannte Einschränkungen.

## 15. Definition of Done

Die Aufgabe ist abgeschlossen, wenn:

- Go-Projekt, Tests und Dokumentation vollständig sind.
- die CLI den beschriebenen Vertrag einhält.
- `--help` und `--version` ohne CSV funktionieren.
- 26 Wörter im Standardlayout 26 beschriftete und 2 leere, gleich große Karten ergeben.
- mehr als 28 Wörter im Standardlayout einen Fehler erzeugen.
- das PDF exakt eine DIN-A4-Seite enthält.
- Text, Raster und Schneidelinien vollständig innerhalb der Seite liegen.
- die eingebettete Schrift Umlaute und `ß` korrekt darstellt.
- alle lokalen Entwicklungsaufgaben ohne lokale Go-Installation über Docker laufen.
- `make fmt`, `make check`, `make build` und `make example` erfolgreich sind.
- CI den nativen Go- und Docker-Workflow prüft.
- die Release-Pipeline fünf Cross-Platform-Binaries und `SHA256SUMS` veröffentlicht.
- README und Beispiele dem tatsächlichen Verhalten entsprechen.
