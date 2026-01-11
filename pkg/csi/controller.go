package csi

import (
	"context"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Controller Service Methods - Stub Implementation for MVP

// 1. 动态创建/删除卷 (Dynamic Provisioning)
// 作用：当用户创建 PVC 时，自动在后端存储系统里“变出”一块盘来。
// MVP 情况：我们只做“静态供给” (Static Provisioning)，即 PV 必须预先手动创建好。
//           因为 HostPath 通常是指向一个已存在的目录，而不是现场创建文件系统。
func (s *Service) CreateVolume(ctx context.Context, req *csi.CreateVolumeRequest) (*csi.CreateVolumeResponse, error) {
	return nil, status.Error(codes.Unimplemented, "CreateVolume not supported in MVP")
}

func (s *Service) DeleteVolume(ctx context.Context, req *csi.DeleteVolumeRequest) (*csi.DeleteVolumeResponse, error) {
	return nil, status.Error(codes.Unimplemented, "DeleteVolume not supported in MVP")
}

// 2. 挂载/卸载卷到节点 (Controller Publish/Unpublish)
// 作用：相当于云厂商的 "Attach Disk" 操作。把一块云盘挂载到某台虚拟机（Node）的设备列表里（/dev/vdb）。
// MVP 情况：HostPath 是本地目录，不需要“Attach”这个动作，它天生就在节点上。
//           所以我们返回 Unimplemented，K8s 会跳过这一步。
func (s *Service) ControllerPublishVolume(ctx context.Context, req *csi.ControllerPublishVolumeRequest) (*csi.ControllerPublishVolumeResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ControllerPublishVolume not supported in MVP")
}

func (s *Service) ControllerUnpublishVolume(ctx context.Context, req *csi.ControllerUnpublishVolumeRequest) (*csi.ControllerUnpublishVolumeResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ControllerUnpublishVolume not supported in MVP")
}

// 3. 验证卷能力
// 作用：检查卷是否存在，以及是否支持某种访问模式（如 ReadWriteMany）。
func (s *Service) ValidateVolumeCapabilities(ctx context.Context, req *csi.ValidateVolumeCapabilitiesRequest) (*csi.ValidateVolumeCapabilitiesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ValidateVolumeCapabilities not supported in MVP")
}

// 4. 列出所有卷
// 作用：列出当前系统里所有的存储卷。通常用于数据恢复或同步。
func (s *Service) ListVolumes(ctx context.Context, req *csi.ListVolumesRequest) (*csi.ListVolumesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ListVolumes not supported in MVP")
}

// 5. 获取存储容量
// 作用：告诉 K8s 存储池还剩多少空间，调度器可以用这个信息。
func (s *Service) GetCapacity(ctx context.Context, req *csi.GetCapacityRequest) (*csi.GetCapacityResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetCapacity not supported in MVP")
}

// 6. 获取控制器能力
// 作用：这是唯一必须实现的方法！
// 它告诉 K8s：“我对面列出的那些功能（创建、删除、扩容等），我到底支持哪几个？”
// MVP 情况：我们返回空列表。这意味着 K8s 知道即使它想调 CreateVolume，我们也干不了，所以它干脆就不调了。
func (s *Service) ControllerGetCapabilities(ctx context.Context, req *csi.ControllerGetCapabilitiesRequest) (*csi.ControllerGetCapabilitiesResponse, error) {
	return &csi.ControllerGetCapabilitiesResponse{
		Capabilities: []*csi.ControllerServiceCapability{
			// 如果我们想支持 CreateVolume，就得在这加:
			// {Type: ...RPC_CREATE_DELETE_VOLUME}
		},
	}, nil
}

// --- 以下是快照和扩容相关 (高级特性) ---

func (s *Service) CreateSnapshot(ctx context.Context, req *csi.CreateSnapshotRequest) (*csi.CreateSnapshotResponse, error) {
	return nil, status.Error(codes.Unimplemented, "CreateSnapshot not supported in MVP")
}

func (s *Service) DeleteSnapshot(ctx context.Context, req *csi.DeleteSnapshotRequest) (*csi.DeleteSnapshotResponse, error) {
	return nil, status.Error(codes.Unimplemented, "DeleteSnapshot not supported in MVP")
}

func (s *Service) ListSnapshots(ctx context.Context, req *csi.ListSnapshotsRequest) (*csi.ListSnapshotsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ListSnapshots not supported in MVP")
}

func (s *Service) ControllerExpandVolume(ctx context.Context, req *csi.ControllerExpandVolumeRequest) (*csi.ControllerExpandVolumeResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ControllerExpandVolume not supported in MVP")
}

func (s *Service) ControllerGetVolume(ctx context.Context, req *csi.ControllerGetVolumeRequest) (*csi.ControllerGetVolumeResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ControllerGetVolume not supported in MVP")
}
