# The website, for trying the site on this computer. See compose.yaml and docs/adr/0040.

FROM node:24-slim
WORKDIR /site
COPY package.json package-lock.json ./
# The only script of ours that this would run sets up the checks before a commit.
RUN npm ci --ignore-scripts
COPY tsconfig.json vite.config.ts ./
COPY scripts/hosting.ts scripts/
COPY src src/
CMD ["node_modules/.bin/vite", "--host", "0.0.0.0", "--port", "5173", "--strictPort"]
