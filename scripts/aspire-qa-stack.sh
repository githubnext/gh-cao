#!/usr/bin/env bash
# Runs the Aspire AppHost against a PostgreSQL server started from host
# binaries, for hosts without a container runtime such as the gh-aw agent
# sandbox used by .github/workflows/aspire-devops-qa.md. See docs/aspire.md.
#
#   scripts/aspire-qa-stack.sh start    start PostgreSQL and the AppHost, wait until healthy
#   scripts/aspire-qa-stack.sh restart  restart the AppHost (rebuilds the server and site)
#   scripts/aspire-qa-stack.sh reset    stop everything and delete the PostgreSQL cluster
#   scripts/aspire-qa-stack.sh stop     stop the AppHost and PostgreSQL
#
# The signed-in dashboard URL is written to "$STATE/dashboard-url" with
# owner-only permissions. It carries a per-run access token: never publish it.
set -euo pipefail

STATE=${CAO_ASPIRE_QA_STATE:-/tmp/gh-aw/agent/aspire-qa}
PORT=${CAO_ASPIRE_QA_POSTGRES_PORT:-54329}
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
APPHOST=(--apphost "$ROOT/server/aspire/apphost.go" --non-interactive --nologo)
export ASPIRE_CLI_TELEMETRY_OPTOUT=true
export PATH="$HOME/.aspire/bin:$PATH"

pg_bin() {
  if command -v initdb > /dev/null 2>&1; then
    dirname "$(command -v initdb)"
    return
  fi
  local candidate
  candidate=$(find /usr/lib/postgresql -path '*/bin/initdb' 2> /dev/null | LC_ALL=C sort -V | tail -n 1)
  if [[ -z "$candidate" ]]; then
    echo "PostgreSQL server binaries (initdb, pg_ctl) were not found" >&2
    exit 1
  fi
  dirname "$candidate"
}

postgres_running() {
  [[ -f "$STATE/pgdata/PG_VERSION" ]] && "$(pg_bin)/pg_ctl" -D "$STATE/pgdata" status > /dev/null 2>&1
}

start_postgres() {
  local bin
  bin=$(pg_bin)
  mkdir -p "$STATE"
  chmod 700 "$STATE"
  if [[ ! -s "$STATE/postgres-password" ]]; then
    (umask 077 && openssl rand -hex 24 > "$STATE/postgres-password")
  fi
  if [[ ! -f "$STATE/pgdata/PG_VERSION" ]]; then
    "$bin/initdb" -D "$STATE/pgdata" -U cao_bootstrap -A scram-sha-256 \
      --pwfile="$STATE/postgres-password" > "$STATE/initdb.log"
  fi
  if ! postgres_running; then
    "$bin/pg_ctl" -D "$STATE/pgdata" -l "$STATE/postgres.log" -w start \
      -o "-c listen_addresses=127.0.0.1 -p $PORT -k $STATE -c max_locks_per_transaction=512" > /dev/null
  fi
  local password
  password=$(< "$STATE/postgres-password")
  if [[ -z $(PGPASSWORD=$password "$bin/psql" -h 127.0.0.1 -p "$PORT" -U cao_bootstrap -d postgres -tAc \
    "SELECT 1 FROM pg_database WHERE datname = 'cao_dashboard'") ]]; then
    PGPASSWORD=$password "$bin/createdb" -h 127.0.0.1 -p "$PORT" -U cao_bootstrap cao_dashboard
  fi
}

start_apphost() {
  CAO_ASPIRE_POSTGRES_URL="postgres://cao_bootstrap:$(< "$STATE/postgres-password")@127.0.0.1:$PORT/cao_dashboard"
  export CAO_ASPIRE_POSTGRES_URL
  export CAO_ASPIRE_COLLECTOR=${CAO_ASPIRE_COLLECTOR:-simulator}
  aspire start --isolated "${APPHOST[@]}"
  aspire wait dashboard --status healthy --timeout "${CAO_ASPIRE_QA_TIMEOUT:-900}" "${APPHOST[@]}"
  aspire describe --format json "${APPHOST[@]}" > "$STATE/describe.json"
  (umask 077 && node -e '
    const describe = JSON.parse(require("node:fs").readFileSync(process.argv[1], "utf8"));
    const url = (describe.resources ?? [])
      .flatMap((resource) => resource.urls ?? [])
      .map((entry) => entry.url)
      .find((value) => value && new URL(value).searchParams.has("access_token"));
    if (!url) throw new Error("the dashboard resource exposes no signed-in URL");
    process.stdout.write(`${url}\n`);
  ' "$STATE/describe.json" > "$STATE/dashboard-url")
  echo "dashboard healthy; signed-in URL written to $STATE/dashboard-url"
}

stop_apphost() {
  aspire stop "${APPHOST[@]}" > /dev/null 2>&1 || true
}

stop_postgres() {
  if postgres_running; then
    "$(pg_bin)/pg_ctl" -D "$STATE/pgdata" -m fast -w stop > /dev/null
  fi
}

case "${1:-}" in
  start)
    start_postgres
    start_apphost
    ;;
  restart)
    stop_apphost
    start_postgres
    start_apphost
    ;;
  reset)
    stop_apphost
    stop_postgres
    rm -rf "$STATE/pgdata" "$STATE/dashboard-url" "$STATE/describe.json"
    ;;
  stop)
    stop_apphost
    stop_postgres
    ;;
  *)
    echo "usage: $0 start|restart|reset|stop" >&2
    exit 2
    ;;
esac
