# 验证指南：Go CSI 驱动 (MVP)

本指南详细说明如何验证 Go 版本 CSI 驱动的功能。除了本地单元测试外，我们强烈建议使用 `kind` (Kubernetes in Docker) 进行集成测试。

## 前置条件

- **Go 1.25+**: 用于编译驱动。
- **Docker**: 用于构建镜像和运行 Kind 集群。
- **Kind**: 用于创建本地 Kubernetes 集群。
- **kubectl**: 用于操作 Kubernetes 集群。

## 1. 构建 Docker 镜像

首先，我们需要将 CSI 驱动打包成 Docker 镜像，以便在 Kubernetes 中运行。

```bash
# 构建镜像
docker build -t mascsi:v0.1.0 .

# 如果使用 Kind，需要将镜像加载到集群节点中
kind load docker-image mascsi:v0.1.0
```

_(注意：你需要先创建一个 Dockerfile，内容参考下文)_

## 2. Kubernetes (Kind) 验证步骤

### 2.1 部署驱动

我们需要通过 Kubernetes 清单文件 (Manifests) 部署驱动。通常包含：

1.  **RBAC**: 非必须，因为 MVP 暂不涉及复杂的 K8s API 调用，但标准做法需要。
2.  **CSIDriver 资源**: 注册驱动。
3.  **DaemonSet / StatefulSet**: 部署驱动容器。

```bash
kubectl apply -f deploy/kubernetes/csi-driver.yaml
kubectl apply -f deploy/kubernetes/node.yaml
```

### 2.2 创建存储类 (StorageClass)

```bash
kubectl apply -f deploy/kubernetes/storageclass.yaml
```

### 2.3 创建 PVC 和 Pod 验证挂载

```bash
# 1. 创建 PVC
kubectl apply -f deploy/kubernetes/pvc.yaml

# 2. 验证 PVC 状态 (应为 Bound)
kubectl get pvc

# 3. 创建使用该 PVC 的 Pod
kubectl apply -f deploy/kubernetes/pod.yaml

# 4. 验证挂载
kubectl exec -it task-pv-pod -- df -h /mnt/data
kubectl exec -it task-pv-pod -- touch /mnt/data/hello_world
```

## 3. 本地 Sanity 测试 (开发调试用)

如果你不想启动 K8s，依然可以使用 `csi-sanity` 进行快速协议验证。

```bash
# 1. 编译
go build -o mascsi-go cmd/mascsi-go/main.go

# 2. 运行驱动 (后台)
./mascsi-go --endpoint unix:///tmp/csi.sock --nodeid test-node &

# 3. 运行测试
csi-sanity -csi.endpoint unix:///tmp/csi.sock -ginkgo.focus="Identity Service" -ginkgo.v
```

## 4. 清理环境

```bash
kubectl delete -f deploy/kubernetes/
kind delete cluster
pkill mascsi-go
rm /tmp/csi.sock
```

## 5. 方式三：手动分步验证 (Manual Validation Record)

以下步骤已于 2026-01-11 在 Kind 环境验证通过：

```bash
# 1. 准备集群 & 镜像
kind create cluster --name mascsi-cluster
docker build -t mascsi:v0.1.0 .
kind load docker-image mascsi:v0.1.0 --name mascsi-cluster

# 2. 部署驱动
kubectl apply -f deploy/kubernetes/csi-driver.yaml
kubectl apply -f deploy/kubernetes/node.yaml
# 验证 Pod 状态
# kubectl get pods -l app=mascsi-node

# 3. 创建资源 (Static Provisioning)
kubectl apply -f deploy/kubernetes/storageclass.yaml
kubectl apply -f deploy/kubernetes/pv.yaml
kubectl apply -f deploy/kubernetes/pvc.yaml
# 验证 PVC 绑定状态 (应为 Bound)
# kubectl get pvc

# 4. 创建 Pod 并验证写入
kubectl apply -f deploy/kubernetes/pod.yaml

# 5. 最终验证指令
kubectl exec -it task-pv-pod -- cat /mnt/data/verified
# 预期输出: CSI Verified
```
