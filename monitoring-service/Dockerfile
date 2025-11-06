# ============================================
# STAGE 1: BUILD
# ============================================
FROM golang:1.23-alpine AS builder

# Instalar dependencias del sistema
RUN apk add --no-cache git

# Establecer directorio de trabajo
WORKDIR /app

# Copiar archivos de dependencias
COPY go.mod go.sum ./

# Descargar dependencias
RUN go mod download

# Copiar todo el código fuente
COPY . .

# Compilar la aplicación
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o monitoring-service .

# ============================================
# STAGE 2: RUNTIME
# ============================================
FROM alpine:latest

# Instalar certificados CA
RUN apk --no-cache add ca-certificates

# Crear usuario no-root
RUN adduser -D -s /bin/sh appuser

# Establecer directorio de trabajo
WORKDIR /app

# Copiar el binario compilado
COPY --from=builder /app/monitoring-service .

# Cambiar ownership
RUN chown appuser:appuser /app/monitoring-service

# Cambiar a usuario no-root
USER appuser

# Exponer puerto
EXPOSE 8083

# Comando para ejecutar
CMD ["./monitoring-service"]