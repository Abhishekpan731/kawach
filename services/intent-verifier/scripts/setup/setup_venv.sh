#!/bin/bash
# Python 3.11 Virtual Environment Setup for Intent Verifier Service

set -e  # Exit on error

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

echo "========================================="
echo "Intent Verifier - Python 3.11 venv Setup"
echo "========================================="
echo ""

# Step 1: Create virtual environment
echo "Step 1: Creating Python 3.11 virtual environment..."
if [ -d "venv" ]; then
    echo "Warning: venv directory already exists. Removing..."
    rm -rf venv
fi

python3.11 -m venv venv
echo "✓ Virtual environment created at: $(pwd)/venv"
echo ""

# Step 2: Activate and upgrade pip
echo "Step 2: Activating venv and upgrading pip..."
source venv/bin/activate
python -m pip install --upgrade pip
echo "✓ pip upgraded to version: $(pip --version)"
echo ""

# Step 3: Install all dependencies
echo "Step 3: Installing all dependencies from requirements.txt..."
echo "This may take several minutes (torch and sentence-transformers are large)..."
pip install -r requirements.txt
echo "✓ All dependencies installed"
echo ""

# Step 4: Verify critical imports
echo "Step 4: Verifying critical imports..."
python -c "
import sentence_transformers
import fastapi
import torch
import redis
print('✓ sentence_transformers:', sentence_transformers.__version__)
print('✓ fastapi:', fastapi.__version__)
print('✓ torch:', torch.__version__)
print('✓ redis:', redis.__version__)
"
echo ""

# Step 5: Generate requirements.lock with pinned versions
echo "Step 5: Generating requirements.lock with pinned versions..."
pip freeze > requirements.lock
echo "✓ requirements.lock generated ($(wc -l < requirements.lock | tr -d ' ') packages)"
echo ""

# Step 6: Show installed package versions
echo "Step 6: Verifying target packages..."
pip list | grep -E "(sentence-transformers|fastapi|torch|redis)" || true
echo ""

# Step 7: Summary
echo "========================================="
echo "Installation Summary"
echo "========================================="
echo "Python version: $(python --version)"
echo "pip version: $(pip --version | cut -d' ' -f2)"
echo "Total packages installed: $(pip list | wc -l | tr -d ' ')"
echo ""
echo "Critical packages:"
pip list | grep -E "(sentence-transformers|fastapi|torch|redis)"
echo ""
echo "✓ Virtual environment setup complete!"
echo "Activate with: source venv/bin/activate"
echo "========================================="
