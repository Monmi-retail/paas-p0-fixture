# Builder pinned by digest (golang:1.22-alpine multi-arch index, read from the public registry API 2026-12-02).
FROM golang:1.22-alpine@sha256:1699c10032ca2582ec89a24a1312d986a3f094aed3d5c1147b19880afe40e052 AS build
WORKDIR /src
COPY go.mod main.go ./
ARG COMMIT=unknown
RUN CGO_ENABLED=0 go build -ldflags "-X main.commit=${COMMIT}" -o /out/fixture .

FROM scratch
# Each commit of the fixture repo sets its own version here: v1, v2, bad (bad also sets HEALTH_MODE=fail), skip.
ENV APP_VERSION=v1
COPY --from=build /out/fixture /fixture
# The platform sets PORT (the service port); the app falls back to 8080.
EXPOSE 8080
ENTRYPOINT ["/fixture"]
