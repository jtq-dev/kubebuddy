#!/usr/bin/env bash
set -euo pipefail

CLUSTER="${CLUSTER:-kubebuddy}"
NS="ownerguard"

echo "==> Creating kind cluster: $CLUSTER"
kind get clusters | grep -q "^${CLUSTER}$" || kind create cluster --name "$CLUSTER"

echo "==> Building OwnerGuard image locally"
docker build -t ownerguard:local ./ownerguard

echo "==> Loading image into kind"
kind load docker-image ownerguard:local --name "$CLUSTER"

echo "==> Creating TLS cert (self-signed) + Kubernetes secret"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

openssl req -x509 -newkey rsa:2048 -sha256 -days 365 -nodes \
  -keyout "$TMP/tls.key" -out "$TMP/tls.crt" \
  -subj "/CN=ownerguard.ownerguard.svc" \
  -addext "subjectAltName=DNS:ownerguard.ownerguard.svc,DNS:ownerguard.ownerguard.svc.cluster.local"

kubectl apply -f ownerguard/config/manifests/rbac.yaml
kubectl apply -f ownerguard/config/manifests/deploy.yaml

kubectl -n "$NS" delete secret ownerguard-tls --ignore-not-found
kubectl -n "$NS" create secret tls ownerguard-tls --cert="$TMP/tls.crt" --key="$TMP/tls.key"

echo "==> Applying webhook config"
kubectl apply -f ownerguard/config/manifests/webhook.yaml

echo "==> Patching caBundle into ValidatingWebhookConfiguration"
CABUNDLE="$(base64 -w 0 < "$TMP/tls.crt")"
kubectl patch validatingwebhookconfiguration ownerguard \
  --type='json' \
  -p="[{'op':'replace','path':'/webhooks/0/clientConfig/caBundle','value':'$CABUNDLE'}]"

echo "==> Waiting for ownerguard rollout"
kubectl -n "$NS" rollout status deploy/ownerguard

echo ""
echo "✅ Demo is ready."
echo "Try:"
echo "  kubectl apply -f ownerguard/examples/bad-deployment.yaml   (should FAIL)"
echo "  kubectl apply -f ownerguard/examples/good-deployment.yaml  (should PASS)"
