FROM golang:1.24-alpine AS build

WORKDIR /src
COPY main.go .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /out/go-ok-server main.go

FROM scratch

COPY --from=build /out/go-ok-server /go-ok-server

EXPOSE 80

ENTRYPOINT ["/go-ok-server"]
