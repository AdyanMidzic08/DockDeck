FROM golang:1.27.4

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /dockdeck ./cmd/server

EXPOSE 8080

CMD ["/dockdeck"]
