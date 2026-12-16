#!/bin/sh
# Runs Vidi as the unprivileged "vidi" user. Images before this one ran as
# root, so an existing library may be owned by root: hand it over once. If the
# files still can't be written (some bind mounts refuse chown), keep running as
# root rather than fail to start, and say how to fix it.
set -e

if [ "$(id -u)" != 0 ]; then
	exec "$@"
fi

uid=$(id -u vidi)
gid=$(id -g vidi)
data_dir=$(dirname "${DB_PATH:-/app/data/movies.db}")

for dir in "$data_dir" /app/posters; do
	mkdir -p "$dir"
	if [ -n "$(find "$dir" ! -user "$uid" -print -quit 2>/dev/null)" ]; then
		chown -R "$uid:$gid" "$dir" 2>/dev/null || true
	fi
done

if su-exec vidi sh -c 'for d in "$1" /app/posters; do [ -w "$d" ] || exit 1; done
	for f in "$1"/*; do [ ! -e "$f" ] || [ -w "$f" ] || exit 1; done' check "$data_dir"; then
	exec su-exec vidi "$@"
fi

echo "vidi: $data_dir or /app/posters can't be written by the vidi user (uid $uid), so Vidi runs as root." >&2
echo "vidi: to fix, on the host run: sudo chown -R $uid:$gid data posters" >&2
exec "$@"
