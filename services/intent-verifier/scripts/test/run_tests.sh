#!/bin/bash
# Quick test runner script for Intent Verifier Service
# Usage: ./run_tests.sh [options]

set -e

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}Intent Verifier - Test Suite Runner${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""

# Activate virtual environment if it exists
if [ -d "venv" ]; then
    echo -e "${YELLOW}Activating virtual environment...${NC}"
    source venv/bin/activate
elif [ -d ".venv" ]; then
    echo -e "${YELLOW}Activating virtual environment...${NC}"
    source .venv/bin/activate
else
    echo -e "${RED}Warning: No virtual environment found. Tests may fail.${NC}"
    echo "Run: python -m venv venv && source venv/bin/activate && pip install -r requirements.txt"
fi

echo ""

# Parse command line arguments
COVERAGE=false
VERBOSE=false
MARKERS=""

while [[ $# -gt 0 ]]; do
    case $1 in
        --coverage|-c)
            COVERAGE=true
            shift
            ;;
        --verbose|-v)
            VERBOSE=true
            shift
            ;;
        --unit)
            MARKERS="-m unit"
            shift
            ;;
        --endpoints)
            MARKERS="-m endpoints"
            shift
            ;;
        --ml)
            MARKERS="-m ml"
            shift
            ;;
        --cache)
            MARKERS="-m cache"
            shift
            ;;
        --integration)
            MARKERS="-m integration"
            shift
            ;;
        *)
            echo -e "${RED}Unknown option: $1${NC}"
            exit 1
            ;;
    esac
done

# Build pytest command
CMD="pytest tests/"

if [ "$VERBOSE" = true ]; then
    CMD="$CMD -v"
fi

if [ "$COVERAGE" = true ]; then
    CMD="$CMD --cov=app --cov-report=term-missing --cov-report=html"
fi

if [ -n "$MARKERS" ]; then
    CMD="$CMD $MARKERS"
fi

echo -e "${YELLOW}Running: $CMD${NC}"
echo ""

# Run tests
eval $CMD

# Show coverage report location if coverage was run
if [ "$COVERAGE" = true ]; then
    echo ""
    echo -e "${GREEN}Coverage report generated: htmlcov/index.html${NC}"
    echo "Open with: open htmlcov/index.html (macOS) or xdg-open htmlcov/index.html (Linux)"
fi

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}Test run complete!${NC}"
echo -e "${GREEN}========================================${NC}"
