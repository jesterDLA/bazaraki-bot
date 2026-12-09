# ---------- BUILD STAGE ----------
FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" \
    -o /out/bazaraki-bot ./cmd/bazaraki-bot \
 && mkdir /out/data

# ---------- RUNTIME STAGE ----------
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /out/bazaraki-bot /bazaraki-bot
# Owned by nonroot so a fresh named volume mounted here is writable.
COPY --from=builder --chown=nonroot:nonroot /out/data /data

USER nonroot:nonroot
ENTRYPOINT ["/bazaraki-bot"]
