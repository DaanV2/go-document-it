# syntax=docker/dockerfile:1

# The builder always runs on the host platform and cross-compiles, so no emulation is needed.
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETOS TARGETARCH
ARG VERSION=dev
ARG COMMIT=""

# Keep the flags in sync with .goreleaser.yaml.
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
    -ldflags "-s -w \
      -X github.com/DaanV2/go-document-it/infrastructure/version.Version=$VERSION \
      -X github.com/DaanV2/go-document-it/infrastructure/version.Commit=$COMMIT" \
    -o /out/go-document-it .

# Alpine rather than scratch: CI systems that run jobs inside the image need a shell.
FROM alpine:3.25

COPY --from=build /out/go-document-it /usr/local/bin/go-document-it

# No USER: GitHub Actions mounts a workspace owned by the runner's user, which another user could not write to.
WORKDIR /work

ENTRYPOINT ["go-document-it"]
