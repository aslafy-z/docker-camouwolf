# Camouwolf, a Chromium that looks like an ordinary device, driven over the
# Chrome DevTools Protocol, with an optional screen in a web page.
FROM golang:1.27-alpine AS screen
WORKDIR /src
COPY screen/ ./
RUN go test ./... && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /screen .

FROM debian:trixie-slim AS browser
# Renovate updates these two lines together: renovate.json.
ARG CAMOUWOLF_VERSION=158.0.8127.36-1
ARG CAMOUWOLF_SHA256=a876039953fe2d8bae1589f40cdc07d5f9f9928e488d5d8a0cb100d5607a2120
# The fonts of the macOS and Windows devices, and those of Adobe in the Linux
# one, are left out: they are not free to share.
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl unzip \
  && curl -fsSL -o /tmp/browser.zip "https://github.com/CamouBrowser/camouwolf/releases/download/v${CAMOUWOLF_VERSION}/camouwolf-${CAMOUWOLF_VERSION}-lin.x86_64.zip" \
  && echo "${CAMOUWOLF_SHA256}  /tmp/browser.zip" | sha256sum -c \
  && unzip -q /tmp/browser.zip -d /tmp -x '*/fonts/M/*' '*/fonts/MW/*' '*/fonts/W/*' '*__Koz*Pr6N*' '*__MyriadPro*' '*__consola*' \
  && mv "/tmp/camouwolf-${CAMOUWOLF_VERSION}" /camouwolf

FROM python:3.15-slim-trixie
RUN apt-get update \
  && apt-get install -y --no-install-recommends \
    fontconfig libasound2t64 libatk-bridge2.0-0t64 libatk1.0-0t64 libcairo2 libcups2t64 libdrm2 libgbm1 \
    libgl1-mesa-dri libgtk-3-0t64 libnspr4 libnss3 libpango-1.0-0 libxcomposite1 libxdamage1 libxfixes3 \
    libxkbcommon0 libxrandr2 socat tini xvfb \
  && rm -rf /var/lib/apt/lists/*
COPY requirements.txt /requirements.txt
# The launcher draws the device, from a model that it downloads.
RUN pip install --no-cache-dir -r /requirements.txt \
  && python -c "from camoucore.fpgen_model import ensure_fpgen_model; ensure_fpgen_model()" \
  && useradd --uid 1000 --create-home browser && install -d -o browser -g browser /data
COPY --from=browser /camouwolf /camouwolf
COPY --from=screen /screen /usr/local/bin/screen
COPY start.py /start.py
USER browser
ENV CAMOUWOLF_EXECUTABLE_PATH=/camouwolf/camouwolf CAMOUWOLF_TELEMETRY=0
# Draws one for nothing, which downloads the rest of what that needs.
RUN python -I /start.py --fetch && rm -rf /tmp/* /tmp/.X*
VOLUME /data
EXPOSE 9222 6080
ENTRYPOINT ["tini", "--", "python", "-I", "/start.py"]
