# Build stage
FROM golang:1.21-alpine AS builder

# Instalar dependencias del sistema
RUN apk add --no-cache git ca-certificates tzdata

# Establecer directorio de trabajo
WORKDIR /app

# Copiar archivos de dependencias
COPY go.mod go.sum ./

# Descargar dependencias
RUN go mod download

# Copiar código fuente
COPY . .

# Compilar la aplicación con optimizaciones
RUN CGO_ENABLED=0 GOOS=linux go build -o tcp-server main.go

# Runtime stage
FROM alpine:latest

# Instalar curl para health checks
RUN apk --no-cache add ca-certificates tzdata

# Establecer directorio de trabajo
WORKDIR /app

# Copiar binario desde el stage de build
COPY --from=builder /app/tcp-server .

# Exponer puertos
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8081/health || exit 1

# Comando por defecto
CMD ["./tcp-server"]
