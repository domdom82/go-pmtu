FROM ubuntu:24.04 AS gobuilder

RUN apt-get update && apt-get install -y \
    build-essential \
    ca-certificates \
    golang-go \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /build
COPY ./main.go ./main.go
COPY ./go.mod /go.sum ./
RUN go mod download
RUN GOOS=linux GOARCH=amd64 go build -o /bin/go-pmtu

FROM ubuntu:24.04 AS go-pmtu
COPY --from=gobuilder /bin/go-pmtu /bin/go-pmtu
ENTRYPOINT ["/bin/go-pmtu"]