FROM golang:1.25-alpine AS backend-builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o server ./cmd/main.go

FROM node:22-alpine AS frontend-builder
WORKDIR /app/front
COPY front/package.json front/package-lock.json* ./
RUN npm install
COPY front/ .
RUN npm run build

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=backend-builder /app/server .

COPY --from=frontend-builder /app/front/dist ./front/dist
EXPOSE 8080

CMD ["./server"]
