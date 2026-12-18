#!/bin/sh
set -e

# Anonymous volume /app/node_modules survives image rebuilds. Re-sync when the
# lockfile changes so new deps (e.g. @hookform/resolvers) appear after compose up.
MARKER=node_modules/.sneakvault-deps-stamp
LOCK_HASH=$(cksum package-lock.json | awk '{print $1" "$2}')

if [ ! -d node_modules ] || [ ! -f "$MARKER" ] || [ "$(cat "$MARKER")" != "$LOCK_HASH" ]; then
  echo "[frontend] package-lock changed — running npm ci..."
  npm ci
  echo "$LOCK_HASH" > "$MARKER"
else
  echo "[frontend] node_modules is up to date"
fi

exec "$@"
