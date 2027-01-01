# syntax=docker/dockerfile:1
# Compile only the small configuration launcher; do not rebuild SolidPing.
FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS launcher
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -buildvcs=false -trimpath -ldflags="-s -w" -o /launcher .

# Keep the published upstream binary, its ICMP file capability, CA store and tzdata.
FROM ghcr.io/solidping/solidping:0.81.0@sha256:472d75c7913b8312556e4bca18a330977ca23290c840a29e885a76f77c5a0e78
COPY --from=launcher /launcher /app/ha-agent-launcher
# The app's own Supervisor data mount is root-owned. The launcher prepares only
# its private state subdirectory and drops privileges before executing SolidPing.
USER 0:0
# Supervisor needs real Docker health transitions to leave its Starting state.
# Use SolidPing's own loopback probe; offline agents correctly become unhealthy.
HEALTHCHECK --interval=10s --timeout=5s --start-period=10s --retries=2 CMD ["/app/solidping", "healthcheck"]
ENTRYPOINT ["/app/ha-agent-launcher"]
