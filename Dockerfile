FROM golang:1.26
WORKDIR /app
COPY . .

RUN go mod download
RUN go build -o mylvus cmd/mylvus/main.go
RUN go build -o migrator cmd/migrator/main.go
RUN apt-get update
RUN apt-get install sqlite3
RUN sqlite3 dbs/data.db
RUN ./migrator
EXPOSE 9000
CMD ["./mylvus"]
