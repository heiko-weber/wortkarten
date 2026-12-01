# wortkarten

`wortkarten` liest Wörter aus einer CSV-Datei und erzeugt daraus druckbare,
gleich große Wortkarten als PDF – zum Beispiel Lern- und Sortierkarten für
Grundschulkinder.

Alle Karten liegen auf **genau einer DIN-A4-Seite**. Jede Karte hat einen
schwarzen Rahmen, der zugleich Schneidelinie ist.

```text
┌───────────┬───────────┬───────────┬───────────┐
│  Ameise   │    Bär    │   Clown   │  Drachen  │
├───────────┼───────────┼───────────┼───────────┤
│ Erdbeere  │  Fußball  │  Giraffe  │ Hüpfburg  │
├───────────┼───────────┼───────────┼───────────┤
│     …     │     …     │     …     │     …     │
├───────────┼───────────┼───────────┼───────────┤
│    Yak    │  Zitrone  │           │           │
└───────────┴───────────┴───────────┴───────────┘
  DIN A4 hoch, 4 Spalten x 7 Zeilen, Karte 50 x 41 mm
```

Das Programm ist ein einzelnes Binary ohne Laufzeitabhängigkeiten; die Schrift
(DejaVu Sans Bold) ist eingebettet, Umlaute und `ß` werden korrekt dargestellt.

## Schnellstart

Nur Docker und GNU Make werden benötigt, keine lokale Go-Installation:

```bash
make example        # erzeugt wortkarten.pdf aus examples/woerter.csv
```

Oder mit einem [Release-Binary](#installation-aus-einem-release):

```bash
./wortkarten-linux-amd64 examples/woerter.csv
```

## Verwendung

```text
wortkarten [Optionen] <csv-datei>
wortkarten --version
wortkarten --help
```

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

Optionen dürfen vor oder nach der CSV-Datei stehen. Ohne `--output` entsteht
`wortkarten.pdf` im aktuellen Verzeichnis; eine vorhandene Ausgabedatei wird
überschrieben.

Beispiele:

```bash
wortkarten examples/woerter.csv
wortkarten examples/woerter.csv --output meine-karten.pdf
wortkarten --output karten.pdf --cols 3 --rows 6 --font-size 18 woerter.csv
wortkarten --version
```

Exitcodes:

| Code | Bedeutung |
|---:|---|
| `0` | Erfolg |
| `1` | Verarbeitungsfehler, z. B. CSV nicht lesbar, zu viele Wörter, Wort passt nicht |
| `2` | Bedienfehler, z. B. fehlende CSV-Datei, unbekannte Option, ungültiger Wert |

Fehlermeldungen gehen nach `stderr`. Bei Eingabe- und Layoutfehlern wird keine
Ausgabedatei angelegt oder verändert.

## CSV-Format

Ein Wort pro Zeile, kodiert als UTF-8 (mit oder ohne BOM):

```text
Ameise
Bär
Fußball
Übung
```

Regeln:

- Als Wort zählt das **erste Feld jeder Zeile**; weitere Felder werden
  ignoriert (`Ameise,Tier` ergibt `Ameise`).
- Umgebende Leerzeichen werden entfernt.
- Leere Zeilen und Zeilen mit leerem ersten Feld werden übersprungen.
- Die Reihenfolge bleibt erhalten, doppelte Wörter sind erlaubt.
- Eine Kopfzeile wird nicht erkannt – sie würde als Wort gedruckt.
- Felder mit Komma oder Anführungszeichen folgen den üblichen CSV-Regeln
  (`"Hund, Katze"`).

Die Karten werden zeilenweise von links oben gefüllt; überzählige Karten
bleiben leer. Eine Beispieldatei mit 26 Wörtern liegt in
[examples/woerter.csv](examples/woerter.csv).

## Layout

- Seite: DIN A4 im Hochformat, 210 mm x 297 mm, immer genau eine Seite.
- Nutzfläche: Seite abzüglich `--margin` an allen vier Seiten.
- Alle Karten sind gleich groß, auch die leeren:

  ```text
  Kartenbreite = (210 mm - 2 * margin) / cols
  Kartenhöhe   = (297 mm - 2 * margin) / rows
  ```

  Im Standardlayout (Rand 5 mm, 4 x 7) sind das 50 mm x 41 mm bei 28 Karten.
- Schneidelinien: ein zusammenhängendes schwarzes Raster; Außenkontur und
  jede innere Linie werden genau einmal gezeichnet.
- Text: fett, horizontal und vertikal zentriert, mit mindestens 2 mm Abstand
  zum Kartenrand.
- Zu breite Wörter werden in Schritten von 0,5 pt von `--font-size` bis
  `--min-font-size` verkleinert. Passt ein Wort auch dann nicht, bricht das
  Programm mit einer Fehlermeldung ab.

## Bekannte Grenzen

- Es entsteht immer genau eine Seite. Höchstens `cols * rows` Wörter passen
  darauf; bei mehr Wörtern bricht das Programm ab, statt eine zweite Seite zu
  erzeugen oder Wörter wegzulassen:

  ```text
  CSV enthält 29 Wörter, das Layout 4x7 bietet jedoch nur 28 Karten
  ```

- Kein automatischer Zeilenumbruch: Jedes Wort steht in einer Zeile.
- Zeichen, die DejaVu Sans Bold nicht enthält (z. B. Emoji oder chinesische
  Schriftzeichen), werden mit einer Fehlermeldung abgelehnt.
- Schriften mit Laufrichtung von rechts nach links oder kontextabhängigen
  Buchstabenformen (z. B. Arabisch, Hebräisch) werden nicht korrekt gesetzt.
- Semikolon-getrennte Dateien werden nicht aufgeteilt; die ganze Zeile gilt
  dann als ein Wort.
- Bei `--margin 0` liegt die Außenkontur auf der Papierkante und wird von
  dieser zur Hälfte abgeschnitten. Viele Drucker können zudem nicht randlos
  drucken; der Standardrand von 5 mm ist dafür ausgelegt.

## Entwicklung mit Docker und Make

Alle Go-Kommandos laufen in einem Container; auf dem Host sind nur Docker und
GNU Make nötig. Erzeugte Dateien gehören dem aufrufenden Benutzer, nicht Root.

| Befehl | Wirkung |
|---|---|
| `make fmt` | Quelltext mit `gofmt` formatieren |
| `make vet` | `go vet ./...` |
| `make test` | `go test -race ./...` |
| `make check` | Formatprüfung (ohne Änderungen), `vet` und Tests |
| `make build` | statisches Binary nach `dist/wortkarten` |
| `make image` | Runtime-Image `wortkarten` bauen |
| `make example` | `wortkarten.pdf` aus der Beispiel-CSV erzeugen |
| `make tidy` | `go mod tidy` |
| `make clean` | `dist/` und `wortkarten.pdf` entfernen |

`make build` erzeugt ein Linux-Binary. Für andere Plattformen:

```bash
make build GOOS=darwin GOARCH=arm64
make build VERSION=v1.2.0
```

Das Runtime-Image lässt sich auch ohne Make verwenden:

```bash
docker build -t wortkarten .
docker run --rm wortkarten --version

docker run --rm \
  --user "$(id -u):$(id -g)" \
  -v "$PWD:/data" \
  -w /data \
  wortkarten examples/woerter.csv --output wortkarten.pdf
```

Die Go-Version steht in `go.mod`. Das Makefile und die GitHub-Workflows lesen
sie von dort; der Standardwert `GO_VERSION` im `Dockerfile` muss dazu passen
(die CI prüft das).

## Build mit lokaler Go-Installation

Wer Go in der Version aus `go.mod` installiert hat, kann direkt bauen:

```bash
go build -o wortkarten ./cmd/wortkarten
go test ./...
./wortkarten examples/woerter.csv
```

## Installation aus einem Release

Fertige Binaries stehen unter
<https://github.com/heiko-weber/wortkarten/releases>:

| Betriebssystem | Architektur | Datei |
|---|---|---|
| Linux | x86-64 | `wortkarten-linux-amd64` |
| Linux | ARM 64 | `wortkarten-linux-arm64` |
| Windows | x86-64 | `wortkarten-windows-amd64.exe` |
| macOS | Intel | `wortkarten-darwin-amd64` |
| macOS | Apple Silicon | `wortkarten-darwin-arm64` |

Die passende Architektur zeigt `uname -m`:

```text
x86_64          -> amd64
aarch64, arm64  -> arm64
```

Linux und macOS:

```bash
chmod +x wortkarten-linux-amd64
./wortkarten-linux-amd64 --version
./wortkarten-linux-amd64 woerter.csv --output wortkarten.pdf
```

Unter macOS muss für ein aus dem Browser geladenes Binary gegebenenfalls
zuerst die Quarantäne-Markierung entfernt werden:

```bash
xattr -d com.apple.quarantine wortkarten-darwin-arm64
```

Windows (PowerShell):

```powershell
.\wortkarten-windows-amd64.exe --version
.\wortkarten-windows-amd64.exe woerter.csv --output wortkarten.pdf
```

### Download prüfen

Jedes Release enthält die Datei `SHA256SUMS`. Sie wird in dasselbe
Verzeichnis wie das Binary geladen:

```bash
sha256sum -c SHA256SUMS                    # alle fünf Binaries vorhanden
sha256sum -c --ignore-missing SHA256SUMS   # nur einzelne Binaries geladen
shasum -a 256 -c --ignore-missing SHA256SUMS   # macOS
```

Unter Windows wird der Hash mit dem Eintrag in `SHA256SUMS` verglichen:

```powershell
Get-FileHash .\wortkarten-windows-amd64.exe -Algorithm SHA256
```

## Versionierung und Releases

Die Versionen folgen [Semantic Versioning](https://semver.org/lang/de/) in
der Form `vMAJOR.MINOR.PATCH`:

- `MAJOR`: inkompatible Änderung
- `MINOR`: neue, abwärtskompatible Funktion
- `PATCH`: Fehlerbehebung

`wortkarten --version` gibt bei einem Release den Tag aus
(`wortkarten v1.2.0`), bei einem lokalen Build `wortkarten development`.

Ein Release entsteht durch einen Tag auf `main`:

```bash
git checkout main
git pull
make check

git tag v1.0.0
git push origin v1.0.0
```

Der Workflow [release.yml](.github/workflows/release.yml) prüft danach den
Tag, führt Formatprüfung, `go vet` und die Tests aus, baut die fünf Binaries
mit `CGO_ENABLED=0`, erzeugt `SHA256SUMS` und veröffentlicht alles als GitHub
Release mit automatisch erzeugten Release Notes. Tags, die nicht exakt
`vMAJOR.MINOR.PATCH` entsprechen, erzeugen kein Release.

Die CI in [ci.yml](.github/workflows/ci.yml) läuft unabhängig davon bei jedem
Push auf `main` und bei Pull Requests.

## Lizenzhinweis zur Schrift

Die eingebettete Schrift DejaVu Sans Bold steht unter der Bitstream-Vera-Lizenz,
siehe [assets/fonts/LICENSE-DejaVu.txt](assets/fonts/LICENSE-DejaVu.txt).
