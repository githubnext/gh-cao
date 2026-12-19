#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
export CAO_DASHBOARD_EXECUTABLE="$PWD/.tmp/cao-dashboard"
pg_virtualenv -t bash -euc '
  export POSTGRES_URL="postgresql://$PGUSER:$PGPASSWORD@127.0.0.1:$PGPORT/$PGDATABASE?sslmode=disable"
  npm --prefix dashboard/site run test:e2e
'
