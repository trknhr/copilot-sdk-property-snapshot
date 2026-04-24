FROM golang:1.24-bookworm AS builder

ARG TARGETOS=linux
ARG TARGETARCH=amd64

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go tool bundler --platform "${TARGETOS}/${TARGETARCH}" --output ./cmd/property-snapshot

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -o /out/property-snapshot ./cmd/property-snapshot

FROM python:3.11-slim-bookworm

ARG MLIT_GEOSPATIAL_MCP_REF=main

ENV PYTHONDONTWRITEBYTECODE=1
ENV PYTHONUNBUFFERED=1
ENV PORT=8080
ENV MLIT_PYTHON_PATH=/opt/mlit-geospatial-mcp/.venv/bin/python
ENV MLIT_SERVER_PATH=/opt/mlit-geospatial-mcp/src/server.py

WORKDIR /app

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates git \
    && rm -rf /var/lib/apt/lists/*

RUN git clone --depth 1 --branch "${MLIT_GEOSPATIAL_MCP_REF}" https://github.com/chirikuuka/mlit-geospatial-mcp.git /opt/mlit-geospatial-mcp \
    && python -m venv /opt/mlit-geospatial-mcp/.venv \
    && /opt/mlit-geospatial-mcp/.venv/bin/pip install --no-cache-dir -r /opt/mlit-geospatial-mcp/requirements.txt

COPY --from=builder /out/property-snapshot /usr/local/bin/property-snapshot
COPY --from=builder /src/scripts /app/scripts

EXPOSE 8080

CMD ["/usr/local/bin/property-snapshot"]
