#!/bin/bash

# Quick test runner script for Azure Terraform unit tests
# This script initializes Go modules and runs the tests

set -e

echo "=========================================="
echo "Azure Terraform Unit Test Runner"
echo "=========================================="
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed. Please install Go 1.21 or higher."
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
echo "✓ Go version: $GO_VERSION"

# Check if Terraform is installed
if ! command -v terraform &> /dev/null; then
    echo "Error: Terraform is not installed. Please install Terraform."
    exit 1
fi

TERRAFORM_VERSION=$(terraform version -json | grep -o '"terraform_version":"[^"]*' | cut -d'"' -f4)
echo "✓ Terraform version: $TERRAFORM_VERSION"
echo ""

# Initialize Go modules if go.sum doesn't exist
if [ ! -f "go.sum" ]; then
    echo "Initializing Go modules..."
    go mod download
    echo "✓ Go modules initialized"
    echo ""
fi

# Run tests
echo "Running tests..."
echo "=========================================="
echo ""

if [ "$1" == "specific" ] && [ -n "$2" ]; then
    echo "Running specific test: $2"
    go test -v -run "$2" -timeout 30m
elif [ "$1" == "parallel" ]; then
    echo "Running all tests in parallel..."
    go test -v -parallel 4 -timeout 30m
else
    echo "Running all tests sequentially..."
    go test -v -timeout 30m
fi

echo ""
echo "=========================================="
echo "Tests completed!"
echo "=========================================="
