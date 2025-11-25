FROM golang:1.22-alpine

WORKDIR /app

# Устанавливаем зависимости для сборки
RUN apk add --no-cache git

# Копируем исходный код
COPY . .

# Устанавливаем swag
RUN go install github.com/swaggo/swag/cmd/swag@v1.16.2

# Генерируем документацию Swagger
RUN swag init -g main.go

# Собираем приложение
RUN go mod tidy
RUN go build -o main .

EXPOSE 8080
CMD ["./main"]