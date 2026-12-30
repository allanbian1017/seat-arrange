# syntax=docker/dockerfile:1
# The website, for trying the site on this computer. See compose.yaml and docs/adr/0040.

FROM node:24-slim
RUN install -d -o node -g node /site
WORKDIR /site
USER 1000:1000
COPY package.json package-lock.json ./
# The only script of ours that this would run sets up the checks before a commit.
RUN --mount=type=cache,target=/home/node/.npm,uid=1000,gid=1000 npm ci --ignore-scripts
COPY tsconfig.json vite.config.ts ./
COPY scripts/hosting.ts scripts/
COPY src src/
EXPOSE 5173
CMD ["node_modules/.bin/vite", "--host", "0.0.0.0", "--port", "5173", "--strictPort"]
