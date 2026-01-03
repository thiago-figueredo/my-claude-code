#!/bin/bash

set -e

echo "Running tests..."
echo "================"

# Run all tests with verbose output
go test ./... -v

echo ""
echo "================"
echo "Test coverage:"
echo "================"

# Run tests with coverage
go test ./... -cover

echo ""
echo "All tests passed!"
