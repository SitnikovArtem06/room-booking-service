#!/bin/sh
set -eu

for file in /docker-entrypoint-initdb.d/migrations/*.sql; do
  echo "Applying migration: ${file}"
  awk '
    /^-- \+goose Up/ { in_up=1; next }
    /^-- \+goose Down/ { in_up=0; next }
    in_up { print }
  ' "$file" | psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB"
done
