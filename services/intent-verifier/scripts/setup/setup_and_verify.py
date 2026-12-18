#!/usr/bin/env python3
"""
Python 3.11 Virtual Environment Setup and Verification Script
Automated setup for Intent Verifier service ML dependencies
"""

import subprocess
import sys
import os
import json
from pathlib import Path

# Color codes for terminal output
GREEN = '\033[0;32m'
YELLOW = '\033[1;33m'
RED = '\033[0;31m'
BLUE = '\033[0;34m'
NC = '\033[0m'  # No Color

def log_info(msg):
    print(f"{GREEN}✓{NC} {msg}")

def log_warning(msg):
    print(f"{YELLOW}⚠{NC} {msg}")

def log_error(msg):
    print(f"{RED}✗{NC} {msg}", file=sys.stderr)

def log_step(step, msg):
    print(f"\n{BLUE}[Step {step}]{NC} {msg}")

def run_command(cmd, cwd=None, capture=False):
    """Execute shell command and return result"""
    try:
        if capture:
            result = subprocess.run(
                cmd,
                cwd=cwd,
                shell=True,
                capture_output=True,
                text=True,
                check=True
            )
            return result.stdout.strip()
        else:
            subprocess.run(cmd, cwd=cwd, shell=True, check=True)
            return None
    except subprocess.CalledProcessError as e:
        log_error(f"Command failed: {cmd}")
        if capture and e.stderr:
            log_error(e.stderr)
        raise

def main():
    # Get script directory
    script_dir = Path(__file__).parent.absolute()
    venv_dir = script_dir / "venv"
    requirements_file = script_dir / "requirements.txt"
    
    print("=" * 60)
    print("Intent Verifier - Python 3.11 Virtual Environment Setup")
    print("=" * 60)
    
    # Step 1: Check Python version
    log_step(1, "Checking Python 3.11 availability...")
    try:
        python_version = run_command("python3.11 --version", capture=True)
        log_info(f"Found: {python_version}")
    except:
        log_error("Python 3.11 not found. Please install Python 3.11 first.")
        sys.exit(1)
    
    # Step 2: Remove existing venv if present
    log_step(2, "Preparing virtual environment directory...")
    if venv_dir.exists():
        log_warning(f"Removing existing venv at: {venv_dir}")
        run_command(f"rm -rf {venv_dir}", cwd=script_dir)
    
    # Step 3: Create virtual environment
    log_step(3, "Creating Python 3.11 virtual environment...")
    run_command("python3.11 -m venv venv", cwd=script_dir)
    log_info(f"Virtual environment created at: {venv_dir}")
    
    # Path to venv python and pip
    venv_python = venv_dir / "bin" / "python"
    venv_pip = venv_dir / "bin" / "pip"
    
    # Step 4: Upgrade pip
    log_step(4, "Upgrading pip...")
    run_command(f"{venv_pip} install --upgrade pip", cwd=script_dir)
    pip_version = run_command(f"{venv_pip} --version", cwd=script_dir, capture=True)
    log_info(f"pip version: {pip_version}")
    
    # Step 5: Install dependencies
    log_step(5, "Installing dependencies from requirements.txt...")
    print(f"{YELLOW}This may take several minutes (torch and sentence-transformers are large)...{NC}")
    run_command(f"{venv_pip} install -r {requirements_file}", cwd=script_dir)
    log_info("All dependencies installed successfully")
    
    # Step 6: Verify critical imports
    log_step(6, "Verifying critical imports...")
    verify_script = """
import sentence_transformers
import fastapi
import torch
import redis
print(f"sentence_transformers: {sentence_transformers.__version__}")
print(f"fastapi: {fastapi.__version__}")
print(f"torch: {torch.__version__}")
print(f"redis: {redis.__version__}")
"""
    
    result = run_command(
        f'{venv_python} -c "{verify_script}"',
        cwd=script_dir,
        capture=True
    )
    
    for line in result.split('\n'):
        if line.strip():
            log_info(line)
    
    # Step 7: Generate requirements.lock
    log_step(7, "Generating requirements.lock with pinned versions...")
    frozen = run_command(f"{venv_pip} freeze", cwd=script_dir, capture=True)
    lock_file = script_dir / "requirements.lock"
    lock_file.write_text(frozen)
    
    package_count = len(frozen.split('\n'))
    log_info(f"requirements.lock generated ({package_count} packages)")
    
    # Step 8: Show target package versions
    log_step(8, "Target package verification...")
    packages_output = run_command(
        f'{venv_pip} list | grep -E "(sentence-transformers|fastapi|torch|redis)"',
        cwd=script_dir,
        capture=True
    )
    print(packages_output)
    
    # Final Summary
    print("\n" + "=" * 60)
    print("Installation Summary")
    print("=" * 60)
    
    python_ver = run_command(f"{venv_python} --version", capture=True)
    total_packages = run_command(f"{venv_pip} list | wc -l", capture=True)
    
    print(f"Python version: {python_ver}")
    print(f"Total packages installed: {total_packages}")
    print(f"\nVirtual environment: {venv_dir}")
    print(f"Activate with: source {venv_dir}/bin/activate")
    print("=" * 60)
    log_info("Virtual environment setup complete!")

if __name__ == "__main__":
    main()
