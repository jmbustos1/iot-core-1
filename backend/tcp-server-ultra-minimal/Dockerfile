# Build stage
FROM golang:1.21-alpine AS builder

# Instalar dependencias de compilación
RUN apk add --no-cache git ca-certificates tzdata

# Establecer directorio de trabajo
WORKDIR /app

# Copiar archivos de módulo y descargar dependencias
COPY go.mod go.sum ./
RUN go mod download

# Copiar el resto del código fuente
COPY . .

# Compilar la aplicación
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

# Comando por defecto
CMD ["./tcp-server"]
