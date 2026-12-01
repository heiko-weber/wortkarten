# Lokale Entwicklung ohne Go-Installation: alle Go-Kommandos laufen im
# dev-Container (siehe Dockerfile). Benötigt werden nur Docker und GNU Make.

.DEFAULT_GOAL := help

DOCKER     ?= docker
IMAGE      ?= wortkarten
DEV_IMAGE  ?= wortkarten-dev
VERSION    ?= development

# go.mod ist die einzige Quelle für die Go-Version.
GO_VERSION := $(shell sed -n 's/^go //p' go.mod)

# Host-UID/-GID, damit im Arbeitsverzeichnis keine Root-Dateien entstehen.
HOST_UID := $(shell id -u)
HOST_GID := $(shell id -g)

DOCKER_BUILD = $(DOCKER) build --build-arg GO_VERSION=$(GO_VERSION)

DEV_RUN = $(DOCKER) run --rm \
	--user $(HOST_UID):$(HOST_GID) \
	-v "$(CURDIR):/workspace" \
	-v wortkarten-gomod:/go/pkg/mod \
	-v wortkarten-gocache:/gocache \
	-w /workspace

.PHONY: help
help: ## Diese Übersicht anzeigen
	@awk 'BEGIN {FS = ":.*## "} /^[a-z-]+:.*## / {printf "  make %-10s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: dev-image
dev-image:
	@$(DOCKER_BUILD) --quiet --target dev -t $(DEV_IMAGE) . >/dev/null

.PHONY: fmt
fmt: dev-image ## Quelltext mit gofmt formatieren
	$(DEV_RUN) $(DEV_IMAGE) gofmt -w .

.PHONY: fmt-check
fmt-check: dev-image
	$(DEV_RUN) $(DEV_IMAGE) sh -c 'files="$$(gofmt -l .)"; \
		if [ -n "$$files" ]; then \
			echo "Nicht formatierte Dateien:"; echo "$$files"; exit 1; \
		fi'

.PHONY: vet
vet: dev-image ## go vet ausführen
	$(DEV_RUN) $(DEV_IMAGE) go vet ./...

.PHONY: test
test: dev-image ## Tests ausführen (mit Race-Detector)
	$(DEV_RUN) $(DEV_IMAGE) go test -race ./...

.PHONY: check
check: fmt-check vet test ## Formatprüfung, vet und Tests

.PHONY: tidy
tidy: dev-image ## go.mod und go.sum aufräumen
	$(DEV_RUN) $(DEV_IMAGE) go mod tidy

.PHONY: build
build: dev-image ## Statisches Binary nach dist/wortkarten bauen (GOOS/GOARCH optional)
	$(DEV_RUN) -e CGO_ENABLED=0 -e GOOS -e GOARCH $(DEV_IMAGE) \
		go build -trimpath \
			-ldflags="-s -w -X main.version=$(VERSION)" \
			-o dist/wortkarten ./cmd/wortkarten

.PHONY: image
image: ## Runtime-Image bauen
	$(DOCKER_BUILD) --build-arg VERSION=$(VERSION) -t $(IMAGE) .

.PHONY: example
example: image ## Beispiel-PDF wortkarten.pdf mit dem Runtime-Image erzeugen
	$(DOCKER) run --rm \
		--user $(HOST_UID):$(HOST_GID) \
		-v "$(CURDIR):/data" \
		-w /data \
		$(IMAGE) examples/woerter.csv --output wortkarten.pdf

.PHONY: clean
clean: ## Build-Ergebnisse und Beispiel-PDF entfernen
	rm -rf dist wortkarten.pdf
