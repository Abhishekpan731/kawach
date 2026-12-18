#!/bin/bash
# Kawach IAM Platform - Helm Deployment Script
# Purpose: Deploy Kawach to Kubernetes with prerequisites check

set -e

echo "======================================"
echo "  Kawach IAM Platform Deployment"
echo "  Helm-based Kubernetes Installation"
echo "======================================"
echo ""

# Color codes for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
NAMESPACE="kawach-iam"
RELEASE_NAME="kawach"
CHART_PATH="./kawach"

# Function to print colored messages
print_status() {
    echo -e "${GREEN}[✓]${NC} $1"
}

print_error() {
    echo -e "${RED}[✗]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[!]${NC} $1"
}

# Step 1: Check prerequisites
echo "Step 1: Checking Prerequisites..."
echo ""

# Check kubectl
if ! command -v kubectl &> /dev/null; then
    print_error "kubectl not found. Please install kubectl:"
    echo "  macOS: brew install kubectl"
    exit 1
fi
print_status "kubectl installed: $(kubectl version --client --short 2>&1 | head -1)"

# Check Helm
if ! command -v helm &> /dev/null; then
    print_warning "Helm not found. Installing Helm..."
    if command -v brew &> /dev/null; then
        brew install helm
        print_status "Helm installed via Homebrew"
    else
        print_error "Homebrew not found. Please install Helm manually:"
        echo "  curl https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 | bash"
        exit 1
    fi
else
    print_status "Helm installed: $(helm version --short)"
fi

# Check Kubernetes cluster
echo ""
echo "Step 2: Checking Kubernetes Cluster..."
echo ""

if ! kubectl cluster-info &> /dev/null; then
    print_error "Kubernetes cluster not running!"
    echo ""
    echo "Options to start a Kubernetes cluster:"
    echo ""
    echo "  1. Docker Desktop (Recommended for macOS):"
    echo "     - Open Docker Desktop"
    echo "     - Go to Settings → Kubernetes"
    echo "     - Enable Kubernetes"
    echo "     - Click 'Apply & Restart'"
    echo ""
    echo "  2. Minikube:"
    echo "     brew install minikube"
    echo "     minikube start"
    echo ""
    echo "  3. Kind:"
    echo "     brew install kind"
    echo "     kind create cluster --name kawach"
    echo ""
    exit 1
fi

print_status "Kubernetes cluster running"
kubectl cluster-info | head -2

# Check context
CURRENT_CONTEXT=$(kubectl config current-context)
print_status "Current context: $CURRENT_CONTEXT"

# Step 3: Validate Helm Chart
echo ""
echo "Step 3: Validating Helm Chart..."
echo ""

if [ ! -d "$CHART_PATH" ]; then
    print_error "Helm chart not found at $CHART_PATH"
    exit 1
fi

# Lint the chart
print_status "Running helm lint..."
helm lint "$CHART_PATH"

print_status "Helm chart validation complete"

# Step 4: Check LocalStack
echo ""
echo "Step 4: Checking LocalStack..."
echo ""

if ! curl -s http://localhost:4566/_localstack/health > /dev/null 2>&1; then
    print_warning "LocalStack not running on localhost:4566"
    echo ""
    echo "To start LocalStack:"
    echo "  pip install localstack"
    echo "  localstack start"
    echo ""
    echo "Or use Docker:"
    echo "  docker run -d -p 4566:4566 localstack/localstack"
    echo ""
    read -p "Continue without LocalStack? (AWS features will be disabled) [y/N]: " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        exit 1
    fi
else
    print_status "LocalStack running on localhost:4566"
fi

# Step 5: Deploy Helm Chart
echo ""
echo "Step 5: Deploying Kawach Helm Chart..."
echo ""

# Check if already installed
if helm list -n "$NAMESPACE" 2>/dev/null | grep -q "$RELEASE_NAME"; then
    print_warning "Release '$RELEASE_NAME' already exists in namespace '$NAMESPACE'"
    read -p "Upgrade existing installation? [y/N]: " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        echo "Upgrading..."
        helm upgrade "$RELEASE_NAME" "$CHART_PATH" \
            --namespace "$NAMESPACE" \
            --wait \
            --timeout 5m
        print_status "Helm chart upgraded successfully"
    fi
else
    echo "Installing Kawach..."
    helm install "$RELEASE_NAME" "$CHART_PATH" \
        --namespace "$NAMESPACE" \
        --create-namespace \
        --wait \
        --timeout 5m
    
    print_status "Helm chart installed successfully"
fi

# Step 6: Verify Deployment
echo ""
echo "Step 6: Verifying Deployment..."
echo ""

# Wait for pods to be ready
print_status "Waiting for pods to be ready..."
kubectl wait --for=condition=ready pod --all -n "$NAMESPACE" --timeout=300s

echo ""
echo "======================================"
echo "  Deployment Summary"
echo "======================================"
echo ""

# Show pods
echo "Pods:"
kubectl get pods -n "$NAMESPACE"

echo ""
echo "Services:"
kubectl get svc -n "$NAMESPACE"

echo ""
echo "PersistentVolumeClaims:"
kubectl get pvc -n "$NAMESPACE"

echo ""
echo "======================================"
echo "  🎉 Deployment Complete!"
echo "======================================"
echo ""
echo "Next Steps:"
echo ""
echo "1. Access MCP Gateway:"
echo "   kubectl port-forward svc/mcp-gateway 8080:8080 9090:9090 2112:2112 -n $NAMESPACE"
echo "   curl http://localhost:8080/health"
echo ""
echo "2. Access Intent Verifier:"
echo "   kubectl port-forward svc/intent-verifier 8081:8081 -n $NAMESPACE"
echo "   curl http://localhost:8081/health"
echo ""
echo "3. Access OPA:"
echo "   kubectl port-forward svc/opa 8181:8181 -n $NAMESPACE"
echo "   curl http://localhost:8181/health"
echo ""
echo "4. View logs:"
echo "   kubectl logs -f deployment/mcp-gateway -n $NAMESPACE"
echo "   kubectl logs -f deployment/intent-verifier -n $NAMESPACE"
echo ""
echo "5. Uninstall (if needed):"
echo "   helm uninstall $RELEASE_NAME -n $NAMESPACE"
echo "   kubectl delete namespace $NAMESPACE"
echo ""
