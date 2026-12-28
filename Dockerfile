# Build arguments
ARG SERVICE_NAME=backend
ARG VERSION=dev
ARG COMMIT=none
ARG BUILD_DATE=unknown

# Builder
FROM golang:alpine AS builder

ARG SERVICE_NAME
ARG VERSION
ARG COMMIT
ARG BUILD_DATE

WORKDIR /src

RUN apk add --no-cache git

COPY .git .git
COPY go.mod go.sum ./
RUN go mod download

COPY cmd cmd
COPY internal internal

RUN CGO_ENABLED=0 go build \
    -buildvcs=true \
    -trimpath \
    -ldflags=" \
        -s -w \
        -X github.com/whicu/buildinfo/internal/buildinfo.ServiceName=${SERVICE_NAME} \
        -X github.com/whicu/buildinfo/internal/buildinfo.Version=${VERSION} \
        -X github.com/whicu/buildinfo/internal/buildinfo.Commit=${COMMIT} \
        -X github.com/whicu/buildinfo/internal/buildinfo.BuildDate=${BUILD_DATE} \
    " \
    -o ./bin/main ./cmd

# Runtime
FROM gcr.io/distroless/static-debian12:nonroot AS runtime

ARG SERVICE_NAME
ARG VERSION
ARG COMMIT
ARG BUILD_DATE

LABEL org.opencontainers.image.title="${SERVICE_NAME}" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${COMMIT}" \
      org.opencontainers.image.created="${BUILD_DATE}"

WORKDIR /src

COPY --from=builder /src/bin/ /src/bin/

EXPOSE 8080

ENTRYPOINT ["/src/bin/main"]
