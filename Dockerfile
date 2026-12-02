FROM --platform=$BUILDPLATFORM golang:1.27 AS build
WORKDIR /go/src/app

COPY go.* .
RUN go mod download

COPY . .

RUN go vet -v ./...
RUN go test -v ./...

ARG TARGETOS TARGETARCH
ARG VERSION
RUN \
    VERSION=${VERSION:-`git tag --sort=-version:refname | head -n 1`} && \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath \
    -ldflags "-s -w -X main.version=$VERSION" \
    -o HellPot ./cmd/HellPot
# empty log directory owned by the non-root user (65532) of the final image
RUN mkdir /logs && chown 65532:65532 /logs


FROM gcr.io/distroless/static-debian13:nonroot
LABEL org.opencontainers.image.source=https://github.com/SirTerrific/HellPot

COPY --from=build /go/src/app/HellPot /app
COPY --from=build /go/src/app/docker_config.toml /config
COPY --from=build --chown=65532:65532 /logs /logs
EXPOSE 8080
# starts as root only to give /logs (often a root owned host folder) to PUID, then runs as PUID
USER 0
ENV PUID=65532 PGID=65532
ENTRYPOINT ["/app", "-c", "/config"]
