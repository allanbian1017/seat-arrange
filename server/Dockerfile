# syntax=docker/dockerfile:1
# The server with a sign-in for tests, for trying the site on this computer. See compose.yaml and docs/adr/0040.

FROM golang:1.27-alpine AS build
WORKDIR /server
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
# "dev" adds the sign-in for tests; see docs/adr/0029.
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -tags dev -o /seats .

FROM scratch
COPY --from=build /seats /
USER 65532:65532
EXPOSE 8080
CMD ["/seats"]
