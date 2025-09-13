ARG GO_VER
FROM golang:${GO_VER} AS builder

WORKDIR /src

# RUN apt-get add --no-cache ca-certificates tzdata

RUN apt-get update && apt-get install -y \
    wget \
    tzdata \
    ca-certificates \
    fonts-liberation \
    libasound2 \
    libatk-bridge2.0-0 \
    libatk1.0-0 \
    libcups2 \
    libdbus-1-3 \
    libgdk-pixbuf2.0-0 \
    libnspr4 \
    libnss3 \
    libx11-xcb1 \
    libxcomposite1 \
    libxdamage1 \
    libxrandr2 \
    xdg-utils \
    libgtk-3-0 \
    && rm -rf /var/lib/apt/lists/*

# Download and install Playwright-Go and its CLI
RUN go install github.com/playwright-community/playwright-go/cmd/playwright@latest

# Install Playwright browsers
RUN playwright install chromium --with-deps

# TODO copy only those directories/files that is really needed
COPY . .
ARG CMD=gmgn_parser/cmd/gmgn_parser

RUN --mount=type=cache,id=${CMD},target=/go/pkg/mod \
    --mount=type=cache,id=${CMD}_cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build  -mod=vendor -buildvcs=false -o app ./${CMD}



EXPOSE 9049 9050

CMD [ "/src/app"]
