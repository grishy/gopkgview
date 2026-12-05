# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder
WORKDIR /build

RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=bind,source=go.sum,target=go.sum \
    --mount=type=bind,source=go.mod,target=go.mod \
    go mod download -x

ARG TARGETARCH
ARG TARGETOS
ARG VERSION=dev
ARG COMMIT=none
ARG COMMIT_DATE=unknown

RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=bind,target=. \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build \
    -trimpath \
    -ldflags="-w -s \
    -X main.version=${VERSION} \
    -X main.commit=${COMMIT} \
    -X main.date=${COMMIT_DATE}" \
    -o /bin/gopkgview

# gopkgview runs `go list`. Thus the runtime image must have the Go toolchain.
FROM golang:1.27-alpine
COPY --from=builder /bin/gopkgview /usr/local/bin/gopkgview

EXPOSE 8080

ENTRYPOINT ["gopkgview"]
CMD ["--root", "/app", "--addr", ":8080", "--skip-browser"]
