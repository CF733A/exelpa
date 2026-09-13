#!/usr/bin/env bash
# Truncates all data tables in the exelpadb database (owners, banks,
# accounts, client_groups, transactions, transit_transactions). Resets
# identity counters. Does NOT touch goose_db_version - migration history
# stays intact.
#
# Usage: scripts/truncate_db.sh [-y|--yes]
#   -y, --yes   skip the confirmation prompt
#
# Reads DB_USER/DB_NAME from .env and runs psql inside the "db"
# docker-compose service, so the db container must be running
# (docker compose up -d db).

set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

if [ -f .env ]; then
  set -a
  source .env
  set +a
fi

: "${DB_USER:?DB_USER is not set (check .env)}"
: "${DB_NAME:?DB_NAME is not set (check .env)}"

TABLES=(accounts banks client_groups owners transactions transit_transactions)

if [[ "${1:-}" != "-y" && "${1:-}" != "--yes" ]]; then
  echo "Это удалит ВСЕ данные из таблиц: ${TABLES[*]} в базе '$DB_NAME'."
  read -r -p "Продолжить? (y/N) " reply
  case "$reply" in
    [yY]|[yY][eE][sS]) ;;
    *) echo "Отменено."; exit 1 ;;
  esac
fi

if docker compose version >/dev/null 2>&1; then
  COMPOSE=(docker compose)
elif command -v docker-compose >/dev/null 2>&1; then
  COMPOSE=(docker-compose)
else
  echo "docker compose не найден в PATH" >&2
  exit 1
fi

joined=$(IFS=,; echo "${TABLES[*]}")
sql="TRUNCATE TABLE ${joined} RESTART IDENTITY CASCADE;"

"${COMPOSE[@]}" exec -T db psql -U "$DB_USER" -d "$DB_NAME" -c "$sql"

echo "Готово: таблицы (${TABLES[*]}) очищены."
