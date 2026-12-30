# The server with a sign-in for tests, for trying the site on this computer. See compose.yaml and docs/adr/0040.

FROM golang:1.27 AS program
WORKDIR /server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server ./
# "dev" adds the sign-in for tests; see docs/adr/0029.
RUN CGO_ENABLED=0 go build -tags dev -o /seats .

FROM scratch
COPY --from=program /seats /
CMD ["/seats"]
