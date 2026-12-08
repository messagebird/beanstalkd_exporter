FROM golang:1.27-alpine AS build-env

WORKDIR /src

# Download dependencies first to make use of the layer cache
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o /out/beanstalkd_exporter .

# Build minimal image with compiled app
FROM scratch
COPY examples/ /etc/beanstalkd_exporter/
COPY --from=build-env /out/beanstalkd_exporter /usr/bin/beanstalkd_exporter
ENTRYPOINT ["beanstalkd_exporter"]
CMD ["-beanstalkd.address", "beanstalkd:11300"]
