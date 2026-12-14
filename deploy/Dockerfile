# Stage 1: Build Vite 6 + React 19 + Tailwind v4 SPA
FROM node:22-alpine AS ui-builder
WORKDIR /src/web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Stage 2: Build static Go 1.23+ binary with embedded SPA
FROM golang:1.23-alpine AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=ui-builder /src/internal/ui/dist ./internal/ui/dist
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /out/rakshak ./cmd/rakshak

# Stage 3: Distroless non-root runtime
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=go-builder /out/rakshak /app/rakshak
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app/rakshak"]
