# ---- build ----
FROM golang:1.24-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
# `docker build --target test .` runs the unit tests inside the build
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/main .

FROM builder AS test
RUN CGO_ENABLED=0 go test ./...

# ---- run (distroless, non-root) ----
FROM gcr.io/distroless/static-debian12
COPY --from=builder /app/main /main
USER nonroot:nonroot
EXPOSE 5000
ENTRYPOINT ["/main"]
