# stage 1 building 
FROM golang:alpine AS builder

WORKDIR /shop


COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o shopServer ./cmd/server
# stage 2 final image 
FROM scratch

COPY --from=builder /shop/shopServer .

USER 10001:10001

ENTRYPOINT ["./shopServer"]