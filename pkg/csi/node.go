package csi

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"k8s.io/utils/mount"
)

// Node Service Methods

// 1. 全局挂载/格式化 (NodeStageVolume)
// 场景：比如你有一块新的块存储设备 /dev/sdc，需要先格式化 (mkfs) 并挂载到一个临时目录。
// MVP 情况：HostPath 直接使用宿主机文件系统，不需要这个步骤。
func (s *Service) NodeStageVolume(ctx context.Context, req *csi.NodeStageVolumeRequest) (*csi.NodeStageVolumeResponse, error) {
	return nil, status.Error(codes.Unimplemented, "NodeStageVolume not supported in MVP")
}

func (s *Service) NodeUnstageVolume(ctx context.Context, req *csi.NodeUnstageVolumeRequest) (*csi.NodeUnstageVolumeResponse, error) {
	return nil, status.Error(codes.Unimplemented, "NodeUnstageVolume not supported in MVP")
}

// 2. 绑定挂载 (NodePublishVolume) - **全村的希望**
// 场景：K8s 把目录路径给你 (TargetPath)，你要把数据源挂载上去。
// 对于 HostPath：就是把宿主机的一个目录 (Source) Bind Mount 到 Pod 里的一个目录 (Target)。
func (s *Service) NodePublishVolume(ctx context.Context, req *csi.NodePublishVolumeRequest) (*csi.NodePublishVolumeResponse, error) {
	// A. 校验请求参数 (这些参数都是 Kubelet 传给我们的)
	
	// 1. VolumeID: 来源自 PV 对象中的 spec.csi.volumeHandle 字段。
	//    如果是静态 PV (如我们 verify-kind.sh 中创建的)，就是你在 yaml 里写的 "volume-1"。
	//    如果是动态创建，就是 CreateVolume 接口返回的那个 ID。
	volumeID := req.GetVolumeId()
	if len(volumeID) == 0 {
		return nil, status.Error(codes.InvalidArgument, "Volume ID missing in request")
	}

	// 2. targetPath: 来源自 Kubelet 自动生成。
	//    路径格式通常是: /var/lib/kubelet/pods/<Pod-UUID>/volumes/kubernetes.io~csi/<PV-Name>/mount
	//    Kubelet 会先在宿主机上创建这个空目录，然后把路径传给我们，让我们往上挂载。
	targetPath := req.GetTargetPath() // 这是 Pod 里的目录路径 (在宿主机上的映射路径)
	if len(targetPath) == 0 {
		return nil, status.Error(codes.InvalidArgument, "Target path missing in request")
	}

	// 3. volumeCapability: 来源自 PVC 和 StorageClass。
	//    比如你在 PVC 里写了 accessModes: [ReadWriteOnce]，或者 volumeMode: Filesystem。
	//    Kubelet 会把这些要求传过来，让我们检查能不能满足（或者根据它是 Filesystem 还是 Block 来决定挂载方式）。
	volumeCapability := req.GetVolumeCapability()
	if volumeCapability == nil {
		return nil, status.Error(codes.InvalidArgument, "Volume capability missing in request")
	}

	// B. 准备数据源 (Source Path)
	// 在真实的云盘场景，这里可能是 /dev/disk/by-id/xxxx
	// 对于 HostPath，我们模拟一下：每个 VolumeID 对应 /tmp/csi-data/ 下的一个子目录
	// **注意**：
	// 1. 代码里这个路径是指 **CSI 容器内部** 的路径。
	// 2. 如果我们在 k8s yaml 里没有把宿主机的目录挂载到容器的 /tmp/csi-data，
	//    那么数据实际上是存在容器的临时文件系统里的（容器重启数丢失）。
	// 3. 生产环境的 HostPath 驱动通常会把宿主机的 /var/lib/csi-data 挂载进容器，
	//    这样代码里写入的才是真正的宿主机持久化目录。
	sourcePath := filepath.Join("/tmp/csi-data", volumeID)

	// 确保源目录存在 (如果不存在就创建，模拟“自动创建盘”)
	if _, err := os.Stat(sourcePath); os.IsNotExist(err) {
		if err := os.MkdirAll(sourcePath, 0750); err != nil {
			return nil, status.Errorf(codes.Internal, "Failed to create source path %s: %v", sourcePath, err)
		}
	}

	// C. 检查是否已经挂载
	// 使用 k8s.io/utils/mount 库来检查
	mounter := mount.New("")
	notMnt, err := mounter.IsLikelyNotMountPoint(targetPath)
	if err != nil && !os.IsNotExist(err) {
		return nil, status.Errorf(codes.Internal, "Error checking if %s is mountpoint: %v", targetPath, err)
	}

	if !notMnt {
		// 已经是挂载点了，说明这步做过了，直接返回成功 (幂等性)
		return &csi.NodePublishVolumeResponse{}, nil
	}

	// D. 创建目标路径 (Target Path)
	// 挂载前，目标目录必须存在
	if err := os.MkdirAll(targetPath, 0750); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to create target path %s: %v", targetPath, err)
	}

	// E. 执行挂载 (核心操作)
	// 相当于执行: mount --bind /tmp/csi-data/<id> <targetPath>
	options := []string{"bind"}
	if req.GetReadonly() {
		options = append(options, "ro")
	}

	fmt.Printf("Mounting %s to %s with options %v\n", sourcePath, targetPath, options)
	if err := mounter.Mount(sourcePath, targetPath, "", options); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to mount %s at %s: %v", sourcePath, targetPath, err)
	}

	return &csi.NodePublishVolumeResponse{}, nil
}

// 3. 卸载卷 (NodeUnpublishVolume)
// 场景：Pod 删除了，要把目录解挂。
func (s *Service) NodeUnpublishVolume(ctx context.Context, req *csi.NodeUnpublishVolumeRequest) (*csi.NodeUnpublishVolumeResponse, error) {
	targetPath := req.GetTargetPath()
	if len(targetPath) == 0 {
		return nil, status.Error(codes.InvalidArgument, "Target path missing in request")
	}

	// A. 检查是否挂载
	mounter := mount.New("")
	notMnt, err := mounter.IsLikelyNotMountPoint(targetPath)
	if err != nil && !os.IsNotExist(err) {
		return nil, status.Errorf(codes.Internal, "Error checking if %s is mountpoint: %v", targetPath, err)
	}

	if notMnt {
		// 没挂载? 那就视作已经成功卸载了 (幂等性)
		return &csi.NodeUnpublishVolumeResponse{}, nil
	}

	// B. 执行卸载
	// 相当于执行: umount <targetPath>
	if err := mounter.Unmount(targetPath); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to unmount %s: %v", targetPath, err)
	}

	return &csi.NodeUnpublishVolumeResponse{}, nil
}

// 4. 获取节点能力
// 告诉 K8s 节点侧支持什么。MVP 返回空，意味着不支持 STAGE (格式化) 和 EXPAND (扩容)。
func (s *Service) NodeGetCapabilities(ctx context.Context, req *csi.NodeGetCapabilitiesRequest) (*csi.NodeGetCapabilitiesResponse, error) {
	return &csi.NodeGetCapabilitiesResponse{
		Capabilities: []*csi.NodeServiceCapability{
			/*
			{
				Type: &csi.NodeServiceCapability_Rpc{
					Rpc: &csi.NodeServiceCapability_RPC{
						Type: csi.NodeServiceCapability_RPC_STAGE_UNSTAGE_VOLUME,
					},
				},
			},
			*/
		},
	}, nil
}

// 5. 获取节点信息
// 主要是告诉 K8s: "我这台机器的 NodeID 是啥"
func (s *Service) NodeGetInfo(ctx context.Context, req *csi.NodeGetInfoRequest) (*csi.NodeGetInfoResponse, error) {
	return &csi.NodeGetInfoResponse{
		NodeId: s.nodeID,
	}, nil
}

func (s *Service) NodeGetVolumeStats(ctx context.Context, req *csi.NodeGetVolumeStatsRequest) (*csi.NodeGetVolumeStatsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "NodeGetVolumeStats not supported in MVP")
}

func (s *Service) NodeExpandVolume(ctx context.Context, req *csi.NodeExpandVolumeRequest) (*csi.NodeExpandVolumeResponse, error) {
	return nil, status.Error(codes.Unimplemented, "NodeExpandVolume not supported in MVP")
}
