#!/bin/sh
set -eu
if [ "${DIRECTORY_MODE:-}" != public ] || [ "${PUBLIC_STATIC_DIR:-}" != /app/public ] || [ -z "${PUBLIC_ORIGIN:-}" ] || [ -z "${PORT:-}" ]; then
  echo "Public host requires DIRECTORY_MODE=public, PUBLIC_STATIC_DIR=/app/public, PUBLIC_ORIGIN=https://<host> and PORT." >&2
  exit 1
fi
case "${PUBLIC_STORAGE:-sqlite}" in
turso)
  if [ -z "${TURSO_DATABASE_URL:-}" ] || [ -z "${TURSO_AUTH_TOKEN:-}" ]; then
    echo "Explicit Turso mode requires database URL and token." >&2; exit 1
  fi
  if [ "$(id -u)" -eq 0 ]; then
    exec setpriv --reuid=10001 --regid=10001 --clear-groups --no-new-privs --bounding-set=-all /app/directory
  fi
  if [ "$(id -u)" -ne 10001 ]; then echo "Expected uid 10001." >&2; exit 1; fi
  exec /app/directory
  ;;
sqlite)
  if [ "${PUBLIC_DATA_DIR:-}" != /data ]; then echo "SQLite requires /data." >&2; exit 1; fi
  ;;
*) echo "Unknown PUBLIC_STORAGE." >&2; exit 1;;
esac
if [ -n "${RAILWAY_VOLUME_MOUNT_PATH:-}" ] && [ "$RAILWAY_VOLUME_MOUNT_PATH" != /data ]; then
  echo "Railway volume must be mounted at /data." >&2
  exit 1
fi
if ! mountpoint -q /data; then
  echo "Refusing to start without a persistent /data volume." >&2
  exit 1
fi
# Railway mounts new volumes as root. Do not change any files recursively.
if [ "$(id -u)" -eq 0 ]; then
  chown 10001:10001 /data
  exec setpriv --reuid=10001 --regid=10001 --clear-groups --no-new-privs --bounding-set=-all /app/directory
fi
if [ "$(id -u)" -ne 10001 ] || [ ! -w /data ]; then
  echo "The public demo must run as uid 10001 with a writable dedicated volume." >&2
  exit 1
fi
exec /app/directory
