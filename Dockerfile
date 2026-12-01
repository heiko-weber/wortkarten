# Muss zur go-Direktive in go.mod passen. Das Makefile übergibt den Wert
# automatisch, die CI prüft die Übereinstimmung.
ARG GO_VERSION=1.27.4

# --- dev: Werkzeug-Container für fmt, vet, test und build -------------------
FROM golang:${GO_VERSION}-bookworm AS dev

# Die Caches liegen außerhalb von $HOME und sind für jede UID beschreibbar,
# damit der Container mit der Host-UID laufen kann.
ENV GOCACHE=/gocache \
    GOFLAGS=-buildvcs=false
RUN mkdir -p /gocache /go/pkg/mod && chmod 1777 /gocache /go/pkg /go/pkg/mod

WORKDIR /workspace

# --- builder: statisches Binary ---------------------------------------------
FROM dev AS builder

ARG VERSION=development

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/gocache \
    CGO_ENABLED=0 go build \
        -trimpath \
        -ldflags="-s -w -X main.version=${VERSION}" \
        -o /out/wortkarten \
        ./cmd/wortkarten

# --- runtime: nur das Binary, unprivilegiert --------------------------------
FROM gcr.io/distroless/static-debian12:nonroot AS runtime

COPY --from=builder /out/wortkarten /usr/local/bin/wortkarten

ENTRYPOINT ["/usr/local/bin/wortkarten"]
