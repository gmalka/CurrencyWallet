FROM golang:1.27.4 AS builder
WORKDIR /src/gw-exchanger

COPY go.mod go.sum ./
RUN go mod download

COPY . ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/gw-exchanger ./cmd

FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /out/gw-exchanger /gw-exchanger
USER 65532:65532
EXPOSE 50051
ENTRYPOINT ["/gw-exchanger"]
