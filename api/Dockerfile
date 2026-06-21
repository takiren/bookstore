FROM golang:1.26.3-bookworm AS builder

WORKDIR /src

# api の go.mod は `replace taki/bs/pkg => ../pkg` を持つため、
# pkg モジュールを api の隣に配置する必要がある。
# このため build context はリポジトリルートを想定している。
COPY pkg/ ./pkg/

WORKDIR /src/api

COPY api/go.mod api/go.sum ./
RUN go mod download

COPY api/ ./

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o server \
    ./cmd/main.go


FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /src/api/server /server

EXPOSE 8080

ENTRYPOINT ["/server"]
