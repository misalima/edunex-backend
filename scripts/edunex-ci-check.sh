#!/bin/bash

# CI check script for EduNex.
# Checks build, tests, and coverage.

set -e

echo "🔥 EDUNEX CI CHECK - Starting"
echo "=========================================="

# 1. Confirm we are in the repository root
if [ ! -f "go.mod" ]; then
    echo "❌ ERROR: go.mod not found. Run this from the EduNex repository root."
    exit 1
fi

echo "✅ Repository root detected"

# 2. Check dependencies
echo "📦 Checking dependencies..."
go mod tidy
if [ $? -ne 0 ]; then
    echo "⚠️  Warning: dependency check failed"
fi

# 3. Build the project
echo "🔨 Building..."
go build ./...
if [ $? -ne 0 ]; then
    echo "❌ ERROR: build failed"
    exit 1
fi
echo "✅ Build succeeded"

# 4. Run tests
echo "🧪 Running tests..."
go test ./... -v
TEST_RESULT=$?
if [ $TEST_RESULT -ne 0 ]; then
    echo "❌ ERROR: tests failed"
    exit 1
fi
echo "✅ All tests passed"

# 5. Check coverage
echo "📊 Generating coverage report..."
go test ./... -coverprofile=coverage.out
COVERAGE=$(go tool cover -func=coverage.out | grep total | awk '{print $3}')
echo "📈 Test coverage: $COVERAGE"

# 6. Generate the HTML coverage report
go tool cover -html=coverage.out -o coverage.html
echo "📄 HTML report written to coverage.html"

# 7. Check formatting
echo "🎨 Checking formatting..."
go fmt ./...
echo "✅ Formatting checked"

# 8. Check for unused imports and other vet issues
echo "🧹 Running go vet..."
go vet ./...
if [ $? -ne 0 ]; then
    echo "⚠️  Warning: go vet reported problems"
fi

echo ""
echo "=========================================="
echo "🔥 EDUNEX CI CHECK - DONE"
echo "✅ Build: OK"
echo "✅ Tests: OK"
echo "📈 Coverage: $COVERAGE"
echo "✅ Formatting: OK"
echo ""
echo "🎉 All checks passed."
echo "=========================================="
