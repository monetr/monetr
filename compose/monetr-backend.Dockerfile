# vim: set ft=dockerfile
FROM golang:1.27.5-trixie
RUN apt-get update && apt-get install -y locales-all tzdata

# Compose runs this container as whatever uid and gid you have on the host, so
# nothing it needs at runtime can live in a home directory. The tools go on the
# default PATH, and the Go caches live under /go where any user can write. The
# goData volume is mounted over /go/pkg/mod and copies those permissions when
# it is first created.
ENV GOCACHE=/go/cache
RUN GOBIN=/usr/local/bin GOMODCACHE=/tmp/gomod GOCACHE=/tmp/gocache \
      go install github.com/cosmtrek/air@v1.29.0 && \
    GOBIN=/usr/local/bin GOMODCACHE=/tmp/gomod GOCACHE=/tmp/gocache \
      go install github.com/go-delve/delve/cmd/dlv@latest && \
    rm -rf /tmp/gomod /tmp/gocache && \
    mkdir -p /go/pkg/mod "$GOCACHE" && \
    chmod 1777 /go/pkg/mod "$GOCACHE"

RUN groupadd -g ${GID:-1000} monetr
RUN useradd -rm -d /home/monetr -s /bin/bash -g root -g monetr -G sudo -u ${PID:-1000} monetr
USER monetr
WORKDIR /home/monetr
