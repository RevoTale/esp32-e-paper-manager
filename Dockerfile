FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS=linux
ARG TARGETARCH
ARG RELEASE_TAG
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags "-s -w -X main.portableReleaseTag=${RELEASE_TAG}" -o /tmp/epaper-manager ./cmd/epaper-manager

RUN install -d -m 0700 /tmp/manager-state/data

FROM gcr.io/distroless/static-debian13:nonroot AS runtime
ARG VCS_REF=unknown
LABEL org.opencontainers.image.source="https://github.com/RevoTale/esp32-e-paper-manager" \
    org.opencontainers.image.licenses="MIT" \
    org.opencontainers.image.revision="${VCS_REF}"
COPY --from=build /tmp/epaper-manager /usr/local/bin/epaper-manager
COPY engine/fontdata/X11-FIXED-NOTICE /usr/share/epaper/notices/X11-FIXED-NOTICE
COPY build/runtime-firmware/bootloader.bin build/runtime-firmware/partition-table.bin \
    build/runtime-firmware/firmware.bin build/runtime-firmware/KIT_SHA256SUMS build/runtime-firmware/WAVESHARE-NOTICE /usr/share/epaper/firmware/
COPY --from=build --chown=65532:65532 /tmp/manager-state/ /
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/epaper-manager"]
CMD ["-help"]
