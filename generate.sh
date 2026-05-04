#!/bin/bash

echo "🔧 Fixing missing dependencies..."

# Clean module cache (optional but helps sometimes)

go clean -modcache

# Download all required dependencies

go mod tidy

# Explicitly ensure gqlgen deps are installed

go get github.com/99designs/gqlgen@v0.17.90

echo "🚀 Running gqlgen generate..."

go run github.com/99designs/gqlgen generate

echo "✅ Done!"
