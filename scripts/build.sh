#!/bin/bash

set -e

echo "Building..."
echo "================"

go build -o cli ./cmd/cli

echo "Build complete!"