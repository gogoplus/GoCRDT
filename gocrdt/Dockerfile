FROM golang:1.20-alpine AS build
RUN apk add --no-cache git
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /bin/crdtkv ./examples/converge

FROM scratch
COPY --from=build /bin/crdtkv /usr/local/bin/crdtkv
ENTRYPOINT ["/usr/local/bin/crdtkv"] 
