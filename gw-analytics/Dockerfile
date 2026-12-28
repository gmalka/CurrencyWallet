FROM golang:1.27.4 AS builder
WORKDIR /src/gw-analytics

COPY go.mod go.sum ./
RUN go mod download

COPY . ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/gw-analytics ./cmd

FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /out/gw-analytics /gw-analytics
USER 65532:65532
ENTRYPOINT ["/gw-analytics"]
