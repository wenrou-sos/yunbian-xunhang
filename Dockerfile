# syntax=docker/dockerfile:1

ARG GO_IMAGE=docker.m.daocloud.io/library/golang:1.27-alpine
ARG RUNTIME_IMAGE=docker.m.daocloud.io/library/alpine:3.22

FROM --platform=$BUILDPLATFORM ${GO_IMAGE} AS build
ARG TARGETOS
ARG TARGETARCH
ARG GOPROXY=https://goproxy.cn,direct
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 \
    GOOS=${TARGETOS:-linux} \
    GOARCH=${TARGETARCH:-$(go env GOARCH)} \
    GOPROXY=${GOPROXY} \
    go build -trimpath -ldflags="-s -w" -o /out/yunbian-xunhang ./cmd/server

FROM ${RUNTIME_IMAGE}
RUN addgroup -S yunbian && adduser -S -G yunbian yunbian
WORKDIR /app
COPY --from=build /out/yunbian-xunhang /usr/local/bin/yunbian-xunhang
RUN mkdir -p /app/data && chown -R yunbian:yunbian /app
USER yunbian
EXPOSE 8080
ENV YUNBIAN_ADDR=0.0.0.0:8080 YUNBIAN_DATA_PATH=/app/data/yunbian.json
ENTRYPOINT ["yunbian-xunhang"]
