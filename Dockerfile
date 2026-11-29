FROM --platform=$BUILDPLATFORM ghcr.io/tinygo-org/tinygo:0.42.0 AS adminpage
ARG RELEASE_TAG
COPY internal/adminserver/index.html /tmp/admin-source.html
RUN sed "s/EPAPER_RELEASE_TAG/${RELEASE_TAG:-EPAPER_RELEASE_TAG}/" /tmp/admin-source.html > /tmp/admin-release.html

FROM --platform=$BUILDPLATFORM ghcr.io/tinygo-org/tinygo:0.42.0 AS build
ENV GOTOOLCHAIN=go1.26.11
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=adminpage /tmp/admin-release.html ./internal/adminserver/index.html
ARG TARGETOS=linux
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -o /tmp/epaper-manager ./cmd/epaper-manager

FROM debian:trixie-slim AS runtime
RUN apt-get update && apt-get install --yes --no-install-recommends ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*
ARG VCS_REF=unknown
LABEL org.opencontainers.image.source="https://github.com/RevoTale/esp32-e-paper-manager" \
    org.opencontainers.image.licenses="MIT" \
    org.opencontainers.image.revision="${VCS_REF}"
COPY --from=build /tmp/epaper-manager /usr/local/bin/epaper-manager
COPY build/runtime-firmware/ /usr/share/epaper/firmware/
RUN install -d -m 0700 -o 65532 -g 65532 /data
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/epaper-manager"]
CMD ["-help"]
