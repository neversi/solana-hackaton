ARG GO_VER
FROM golang:${GO_VER}-alpine AS builder

WORKDIR /src

RUN apk add --no-cache ca-certificates tzdata

# TODO copy only those directories/files that is really needed
COPY . .
ARG CMD=ethereumfilter/cmd/ethereumfilter

RUN --mount=type=cache,id=${CMD},target=/go/pkg/mod \
    --mount=type=cache,id=${CMD}_cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build  -mod=vendor -buildvcs=false -o app ./${CMD}


FROM scratch

WORKDIR /app

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /src/app ./app
# TODO optimize / remove


EXPOSE 9049 9050

CMD [ "./app", "-fromID=0", "-toID=10000", "-shardType=WALLET", "-blockchainSymbol=ETH" ]