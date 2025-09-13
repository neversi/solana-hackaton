ARG GO_VER
FROM golang:${GO_VER}-alpine AS builder

WORKDIR /src

# TODO copy only those directories/files that is really needed
COPY . .
ARG CMD=userfilter/deploy/migration

# TODO vendor?
RUN --mount=type=cache,id=${CMD},target=/go/pkg/mod \
    --mount=type=cache,id=${CMD}_cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build  -mod=vendor -buildvcs=false -o app ./${CMD}


FROM scratch

# RUN apt update && apt install -y net-tools && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /src/app ./app
COPY --from=builder /src/userfilter/db/migrations/postgres/ ./migrations/postgres/

CMD [ "./app" ]
