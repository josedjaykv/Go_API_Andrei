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
# CGO_ENABLED=0: Compilación estática (sin dependencias de C)
# -ldflags="-w -s": Reduce el tamaño del binario
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o auth-service .

# ============================================
# STAGE 2: RUNTIME
# ============================================
FROM alpine:latest

# Instalar certificados CA (para HTTPS)
RUN apk --no-cache add ca-certificates

# Crear usuario no-root por seguridad
RUN adduser -D -s /bin/sh appuser

# Establecer directorio de trabajo
WORKDIR /app

# Copiar el binario compilado desde el stage anterior
COPY --from=builder /app/auth-service .

# Cambiar ownership al usuario no-root
RUN chown appuser:appuser /app/auth-service

# Cambiar a usuario no-root
USER appuser

# Exponer puerto
EXPOSE 8081

# Comando para ejecutar la aplicación
CMD ["./auth-service"]