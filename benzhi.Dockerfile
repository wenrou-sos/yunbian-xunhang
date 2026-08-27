FROM golang:1.23.12-bookworm

ENV GOTOOLCHAIN=local
WORKDIR /app

ARG TARGETARCH
ARG NODE_VERSION=22.18.0
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl xz-utils \
    && case "${TARGETARCH}" in \
         amd64) node_arch=x64; node_sha=c1bfeecf1d7404fa74728f9db72e697decbd8119ccc6f5a294d795756dfcfca7 ;; \
         arm64) node_arch=arm64; node_sha=04fca1b9afecf375f26b41d65d52aa1703a621abea5a8948c7d1e351e85edade ;; \
         *) echo "unsupported architecture: ${TARGETARCH}" >&2; exit 1 ;; \
       esac \
    && archive="node-v${NODE_VERSION}-linux-${node_arch}.tar.xz" \
    && curl -fsSLO "https://nodejs.org/dist/v${NODE_VERSION}/${archive}" \
    && echo "${node_sha}  ${archive}" | sha256sum -c - \
    && tar -xJf "${archive}" -C /usr/local --strip-components=1 \
    && rm -f "${archive}" \
    && rm -rf /var/lib/apt/lists/*

COPY go.mod ./
RUN go mod download

COPY . .
RUN cd frontend && npm install && npm run build
RUN go build ./...

CMD ["bash"]
