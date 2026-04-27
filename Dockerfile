# 1. Etapa de compilación (Sincronizada a tu versión 1.26)
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copiamos archivos de dependencias
COPY go.mod go.sum ./
RUN go mod download

# Copiamos el resto del código
COPY . .

# Compilamos el binario estático
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/api/main.go

# 2. Etapa de ejecución (Imagen final ultra ligera)
FROM alpine:latest
WORKDIR /root/
# Copiamos el binario y los datos necesarios
COPY --from=builder /app/main .
COPY --from=builder /app/data_parquet ./data_parquet

EXPOSE 8080
CMD ["./main"]