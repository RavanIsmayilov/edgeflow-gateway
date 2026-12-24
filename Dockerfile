FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/...

# No shell and no package manager; runs as UID 65532.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ /usr/local/bin/
USER 65532:65532
EXPOSE 8443 9090
HEALTHCHECK --interval=5s --timeout=3s --start-period=5s CMD ["edgeflowctl", "health"]
ENTRYPOINT ["edgeflow"]
CMD ["--config", "/etc/edgeflow/edgeflow.yaml"]
