# Builder pinned by digest (golang:1.22-alpine multi-arch index, read from the public registry API 2026-12-02).
FROM golang:1.22-alpine@sha256:1699c10032ca2582ec89a24a1312d986a3f094aed3d5c1147b19880afe40e052 AS build
WORKDIR /src
COPY go.mod main.go ./
ARG COMMIT=unknown
RUN CGO_ENABLED=0 go build -ldflags "-X main.commit=${COMMIT}" -o /out/fixture .

# Probe variant: the same app on a small base with network tools (curl, dig, nc) for isolation checks.
# alpine:3.22 multi-arch index, read from the public registry API 2026-12-08.
FROM alpine:3.22@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f
RUN apk add --no-cache curl bind-tools netcat-openbsd
COPY --from=build /out/fixture /fixture
ENV APP_VERSION=probe
USER 10001
# The platform sets PORT (the service port); the app falls back to 8080.
EXPOSE 8080
ENTRYPOINT ["/fixture"]
