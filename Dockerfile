# Stage 1: Build the Go binary using a modern, matching toolchain matching your environment
FROM --platform=$BUILDPLATFORM golang:1.26.2-alpine AS builder

WORKDIR /app

# Copy tracking blocks first to optimize layer caching
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build with targeted architecture settings
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o kube-auto-sizer ./cmd/kube-auto-sizer

# Stage 2: Minimalist, multi-architecture secure distroless container 
FROM gcr.io/distroless/static-debian12:latest

COPY --from=builder /app/kube-auto-sizer /kube-auto-sizer

USER 65532:65532

ENTRYPOINT ["/kube-auto-sizer"]