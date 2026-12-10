# syntax=docker/dockerfile:1

# ---- Stage 1: build the Vue frontend ----
FROM --platform=$BUILDPLATFORM node:22-alpine AS frontend
WORKDIR /src
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
# output goes to /src/../dist (vite outDir is ../dist)
RUN npm run build

# ---- Stage 2: build the Go binary (cross-compiled) ----
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS backend
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
ENV CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH
COPY go.mod ./
RUN go mod download
COPY main.go ./
COPY internal/ ./internal/
COPY --from=frontend /dist ./dist
RUN go build -trimpath -ldflags="-s -w" -o /out/ezmovie .

# ---- Stage 3: minimal runtime ----
FROM alpine:3.21
RUN addgroup -S ezmovie && adduser -S -G ezmovie ezmovie \
    && apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=backend /out/ezmovie /app/ezmovie
COPY --from=frontend /dist /app/dist
USER ezmovie
ENV EZ_MOVIE_DATA_DIR=/data
EXPOSE 3000
VOLUME /data
ENTRYPOINT ["/app/ezmovie"]
