# Base images are pinned to exact versions so builds are repeatable. Bump them
# on purpose (and rebuild) to pick up security fixes.

#
# Backend
#
# Same Alpine release as the runtime image: the server is built with cgo
# against musl, so it must not need a newer musl than it runs on.
FROM golang:1.26.12-alpine3.24 AS server

WORKDIR /server

# We can copy the whole server folder, since our .dockerignore file
# will filter out stuff we don't want in the final image.
COPY server/ ./

# Required so we can build with cgo
RUN apk update && apk add --no-cache musl-dev gcc build-base

# CGO_CFLAGS: https://github.com/mattn/go-sqlite3/issues/1164#issuecomment-1635253695
RUN go mod download && GOOS=linux CGO_ENABLED=1 CGO_CFLAGS="-D_LARGEFILE64_SOURCE" go build -o ./watcharr

#
# Frontend
#
FROM node:24.21.0-alpine3.24 AS ui

WORKDIR /app
COPY package*.json vite.config.ts svelte.config.js tsconfig.json ./
COPY ./src ./src
COPY ./static ./static

# npm ci installs exactly what package-lock.json lists.
RUN npm ci && npm run build

#
# Production
#
FROM node:24.21.0-alpine3.24 AS runner

# Pick up Alpine security fixes released since the base image was built.
# su-exec drops from root to the `node` user in the entrypoint.
RUN apk upgrade --no-cache && apk add --no-cache su-exec

COPY --from=server /server/watcharr /
COPY --from=ui /app/build /ui
COPY --from=ui /app/package.json /app/package-lock.json /ui/
COPY docker-entrypoint.sh /docker-entrypoint.sh

# Install just the prod dependencies for final step.
# We --ignore-scripts, to stop the `prepare` script from auto-
# running, which is only meant for development (will error).
RUN cd /ui && npm ci --omit=dev --ignore-scripts=true && chmod 755 /docker-entrypoint.sh

# Nothing runs npm, npx or yarn after this point. Removing them (and their
# bundled dependencies) leaves less to patch and less to attack.
RUN rm -rf /usr/local/lib/node_modules/npm /usr/local/lib/node_modules/corepack \
	/usr/local/bin/npm /usr/local/bin/npx /usr/local/bin/corepack \
	/opt/yarn-* /usr/local/bin/yarn /usr/local/bin/yarnpkg

ENV WATCHARR_DATA=/data

EXPOSE 3080

# Runs the server as the unprivileged `node` user (see docker-entrypoint.sh).
ENTRYPOINT ["/docker-entrypoint.sh"]
