# syntax=docker/dockerfile:1

# --- build stage ------------------------------------------------------------
FROM golang:1.26-alpine AS build
WORKDIR /src

# Download modules first so this layer caches unless go.mod/go.sum change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# Static binary so it runs in a distroless/scratch image.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/terminal ./cmd/terminal

# --- runtime stage ----------------------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /
COPY --from=build /out/terminal /terminal
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/terminal"]
