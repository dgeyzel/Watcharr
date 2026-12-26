#!/bin/sh
# Starts Watcharr as the unprivileged `node` user.
#
# The container starts as root only to make the data directory writable:
# hosts like Railway mount volumes owned by root, and older installs wrote
# their files as root. Then it drops to `node` for good.
#
# If the container is already started as a non-root user (compose `user:`,
# `docker run --user`, Kubernetes runAsNonRoot), it runs as that user and
# the data directory must already be writable by it.
set -e

if [ "$(id -u)" != "0" ]; then
	exec /watcharr "$@"
fi

DATA="${WATCHARR_DATA:-/data}"
mkdir -p "$DATA"
# Can fail on some bind mounts (e.g. Docker Desktop on Windows), which are
# writable by everyone anyway.
chown -R node:node "$DATA" 2>/dev/null || true

exec su-exec node /watcharr "$@"
