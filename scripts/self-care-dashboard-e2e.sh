#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
export CAO_DASHBOARD_EXECUTABLE="$PWD/.tmp/cao-dashboard"

# pg_virtualenv needs /var/log/postgresql, which agent sandboxes cannot create.
pg_bin=$(printf '%s\n' /usr/lib/postgresql/*/bin | sort -V | tail -n 1)
pg_dir=$(mktemp -d)
trap '"$pg_bin/pg_ctl" -D "$pg_dir/data" -m immediate stop > /dev/null 2>&1 || true; rm -rf "$pg_dir"' EXIT
pg_port=$(node -e 'const s = require("node:net").createServer().listen(0, "127.0.0.1", () => { console.log(s.address().port); s.close(); })')

"$pg_bin/initdb" -D "$pg_dir/data" -U cao --auth=trust --no-sync > /dev/null
"$pg_bin/pg_ctl" -D "$pg_dir/data" -l "$pg_dir/log" -w start > /dev/null \
  -o "-p $pg_port -k $pg_dir -c listen_addresses=127.0.0.1" || { cat "$pg_dir/log" >&2; exit 1; }

export POSTGRES_URL="postgresql://cao@127.0.0.1:$pg_port/postgres?sslmode=disable"
npm --prefix dashboard/site run test:e2e
