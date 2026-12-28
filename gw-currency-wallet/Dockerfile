FROM golang:1.27.4 AS builder
WORKDIR /src/gw-currency-wallet

COPY go.mod go.sum ./
RUN go mod download

COPY . ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/gw-currency-wallet ./cmd

FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /out/gw-currency-wallet /gw-currency-wallet
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/gw-currency-wallet"]
