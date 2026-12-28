FROM golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /validator-health ./cmd
RUN mkdir /data

# Nothing but the static binary and the root certificates.
FROM scratch
LABEL org.opencontainers.image.source=https://github.com/0xste/validator-health
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /validator-health /validator-health
# pubkeys.yml is read from here and the CSVs are written here.
COPY --from=build --chown=65532:65532 /data /data
WORKDIR /data
USER 65532:65532
ENTRYPOINT ["/validator-health"]
