FROM golang:1.26
WORKDIR /app
COPY . .

RUN go mod download && \
    go build -o mylvus cmd/mylvus/main.go && \
    go build -o migrator cmd/migrator/main.go && \
    apt-get update && \
    apt-get install -y sqlite3 && \
    mkdir -p dbs && \
    ./migrator

EXPOSE 9000
CMD ["./mylvus"]
