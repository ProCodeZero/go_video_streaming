#!/bin/bash
set -e
echo "🚀 Running user-svc database migrations..."

# Ensure goose is installed locally
if ! command -v goose &> /dev/null; then
    echo "goose not found. Installing..."
    go install github.com/pressly/goose/v3/cmd/goose@latest
fi

# Run migrations against the exposed local Postgres port
goose -dir services/user-svc/sql/schema postgres "postgresql://admin:root@localhost:5432/userdb?sslmode=disable" up

echo "✅ Migrations complete!"
