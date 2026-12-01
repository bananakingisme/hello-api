# syntax=docker/dockerfile:1
#
# Exercise 5.1: a multi-stage build. Fill in the TODOs; `make docker-build` must work
# and the final image should be well under 20 MB.

# ---- build stage ----------------------------------------------------------
# TODO: FROM golang:1.26-alpine AS build
#   Stretch: add --platform=$BUILDPLATFORM so the compiler runs natively and
#   cross-compiles for each target (see TARGETOS/TARGETARCH below). No QEMU needed.

# TODO: WORKDIR /src

# TODO: copy only go.mod (and go.sum once you have dependencies) and run `go mod download`,
#   so this layer stays cached until your dependencies change.
#   Use a cache mount: RUN --mount=type=cache,target=/go/pkg/mod go mod download

# TODO: copy the rest of the source

# TODO: declare the build args: TARGETOS, TARGETARCH (set by buildx), VERSION=dev, COMMIT=none

# TODO: build a static binary to /out/hello-api:
#   CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
#     -ldflags "-s -w -X main.version=${VERSION} -X main.commit=${COMMIT}" \
#     -o /out/hello-api ./cmd/hello-api
#   Add cache mounts for /go/pkg/mod and /root/.cache/go-build.

# ---- runtime stage --------------------------------------------------------
# TODO: FROM gcr.io/distroless/static-debian12:nonroot
# TODO: COPY --from=build /out/hello-api /hello-api
# TODO: EXPOSE 8080
# TODO: USER 65532:65532   (numeric! Kubernetes runAsNonRoot cannot verify a user *name*)
# TODO: ENTRYPOINT ["/hello-api"]
