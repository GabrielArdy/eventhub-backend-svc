#!/bin/sh
# Regenerates all proto and sqlc output repo-wide — the only command a
# developer needs after editing any .proto or .sql file
# (06-monorepo-structure.md §3.7).
set -e

cd "$(dirname "$0")/.."

echo "Generating proto..."
(cd proto && buf generate)

for svc in services/*/; do
    if [ -f "${svc}sqlc.yaml" ]; then
        echo "Generating sqlc for ${svc}..."
        (cd "$svc" && sqlc generate)
    fi
done
