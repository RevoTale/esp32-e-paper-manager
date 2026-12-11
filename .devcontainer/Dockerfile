# Official TinyGo toolchain; verified Debian Trixie base in the source environment.
FROM ghcr.io/tinygo-org/tinygo:0.45.0
USER root
ENV GOTOOLCHAIN=go1.27.5
RUN go version
RUN apt-get update && apt-get install --yes --no-install-recommends \
    build-essential bison ca-certificates ccache cmake flex git gperf \
    libffi-dev libssl-dev libusb-1.0-0 ninja-build python3 python3-pip python3-venv wget xz-utils \
    && rm -rf /var/lib/apt/lists/*
COPY install-clang-tidy.sh /tmp/install-clang-tidy.sh
RUN bash /tmp/install-clang-tidy.sh && rm /tmp/install-clang-tidy.sh
ARG ESP_IDF_VERSION=v6.1.1
ARG ESP_IDF_COMMIT=051e4c4eb20346e043cdd47bc388fde75ff8af63
ENV IDF_PATH=/opt/esp-idf
ENV IDF_TOOLS_PATH=/opt/espressif
# Python is used only by official ESP-IDF build tools, not application runtime.
RUN git clone --branch "${ESP_IDF_VERSION}" --depth 1 \
    https://github.com/espressif/esp-idf.git "${IDF_PATH}" \
    && test "$(git -C "${IDF_PATH}" rev-parse HEAD)" = "${ESP_IDF_COMMIT}" \
    && git -C "${IDF_PATH}" submodule update --init --recursive --depth 1 \
    && "${IDF_PATH}/install.sh" esp32
RUN /bin/bash -c '. "$IDF_PATH/export.sh" && idf.py --version'
