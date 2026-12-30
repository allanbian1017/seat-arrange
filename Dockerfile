# The parts of compose.yaml, for trying the site on this computer. The real site uses none of this; see docs/adr/0040.

FROM golang:1.27 AS emulator
COPY server/firestore.sh /
RUN cp "$(/firestore.sh --file)" /firestore.jar

FROM eclipse-temurin:25-jre AS database
COPY --from=emulator /firestore.jar /
CMD ["java", "-jar", "/firestore.jar", "--host=0.0.0.0", "--port=8080"]

FROM golang:1.27 AS program
WORKDIR /server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server ./
# "dev" adds the sign-in for tests; see docs/adr/0029.
RUN CGO_ENABLED=0 go build -tags dev -o /seats .

FROM scratch AS server
COPY --from=program /seats /
CMD ["/seats"]

FROM node:24-slim AS website
WORKDIR /site
COPY package.json package-lock.json ./
# The only script of ours that this would run sets up the checks before a commit.
RUN npm ci --ignore-scripts
COPY tsconfig.json vite.config.ts ./
COPY scripts/hosting.ts scripts/
COPY src src/
CMD ["node_modules/.bin/vite", "--host", "0.0.0.0", "--port", "5173", "--strictPort"]
