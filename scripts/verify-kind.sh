#!/bin/bash
set -e

CLUSTER_NAME="mascsi-verify"
IMAGE_NAME="mascsi:v0.1.0"

echo "🚀 Starting Kind Verification for mascsi..."

# 1. Create Cluster
if kind get clusters | grep -q "^$CLUSTER_NAME$"; then
    echo "✅ Cluster '$CLUSTER_NAME' already exists"
else
    echo "📦 Creating Kind cluster '$CLUSTER_NAME'..."
    kind create cluster --name "$CLUSTER_NAME"
fi

# 2. Build Image
echo "🔨 Building Docker image..."
docker build -t "$IMAGE_NAME" .

# 3. Load Image
echo "🚚 Loading image into Kind..."
kind load docker-image "$IMAGE_NAME" --name "$CLUSTER_NAME"

# 3.5 Cleanup Old Resources
echo "🧹 Cleaning up old resources..."
kubectl --context "kind-$CLUSTER_NAME" delete pod task-pv-pod --ignore-not-found
kubectl --context "kind-$CLUSTER_NAME" delete pvc mascsi-pvc --ignore-not-found
kubectl --context "kind-$CLUSTER_NAME" delete pv mascsi-pv --ignore-not-found
kubectl --context "kind-$CLUSTER_NAME" delete storageclass mascsi-hostpath --ignore-not-found

# 4. Deploy Manifests
echo "🚀 Deploying Driver and Resources..."
kubectl --context "kind-$CLUSTER_NAME" apply -f deploy/kubernetes/csi-driver.yaml
kubectl --context "kind-$CLUSTER_NAME" apply -f deploy/kubernetes/node.yaml
kubectl --context "kind-$CLUSTER_NAME" apply -f deploy/kubernetes/storageclass.yaml
kubectl --context "kind-$CLUSTER_NAME" apply -f deploy/kubernetes/pv.yaml

# 5. Wait for Driver
echo "⏳ Waiting for Driver Pods..."
kubectl --context "kind-$CLUSTER_NAME" wait --for=condition=ready pod -l app=mascsi-node --timeout=60s

# 6. Create Workload (PVC + Pod)
echo "💾 Creating PVC and Test Pod..."
kubectl --context "kind-$CLUSTER_NAME" apply -f deploy/kubernetes/pvc.yaml
kubectl --context "kind-$CLUSTER_NAME" apply -f deploy/kubernetes/pod.yaml

# 7. Wait for Pod
echo "⏳ Waiting for Test Pod to be Ready..."
kubectl --context "kind-$CLUSTER_NAME" wait --for=condition=ready pod task-pv-pod --timeout=60s

# 8. Verify Mount
echo "🔍 Verifying Mount..."
OUTPUT=$(kubectl --context "kind-$CLUSTER_NAME" exec task-pv-pod -- cat /mnt/data/verified 2>/dev/null || echo "not found")

if [ "$OUTPUT" == "CSI Verified" ]; then
    echo "🎉 SUCCESS: Verification File Found! Content: $OUTPUT"
else
    echo "❌ FAILURE: Verification file not found or incorrect. Content: $OUTPUT"
    exit 1
fi

echo "✅ Done!"
