package csi

import (
	"context"

	"github.com/container-storage-interface/spec/lib/go/csi"
)

const (
	DriverName    = "hostpath.masallsome.com"
	DriverVersion = "0.1.0"
)

// Service implements the CSI services
type Service struct {
	csi.UnimplementedIdentityServer
	csi.UnimplementedControllerServer
	csi.UnimplementedNodeServer
	nodeID string
}

// New 创建一个新的 CSI 服务实例
// 这里我们不仅传入 nodeID，还初始化了一个 Service 结构体，
// 这个结构体将同时作为 Identity, Node, 和 Controller 服务的具体实现。
func New(nodeID string) *Service {
	return &Service{
		nodeID: nodeID,
	}
}

// Identity Service Methods (身份服务接口实现)

// GetPluginInfo 返回插件的名称和版本。
// K8s 使用此名称来区分不同的 CSI 驱动（例如在 StorageClass 的 provisioner 字段中指定）。
func (s *Service) GetPluginInfo(ctx context.Context, req *csi.GetPluginInfoRequest) (*csi.GetPluginInfoResponse, error) {
	return &csi.GetPluginInfoResponse{
		Name:          DriverName,    // "hostpath.masallsome.com"
		VendorVersion: DriverVersion, // "0.1.0"
	}, nil
}

// GetPluginCapabilities 返回插件的**全局**能力。
// 在 MVP 阶段，我们不需要 CONTROLLER_SERVICE (控制面服务) 能力，
// 也不需要 VOLUME_ACCESSIBILITY_CONSTRAINTS (拓扑感知) 能力。
// 返回空列表意味着我们是一个最基础的 CSI 插件。
func (s *Service) GetPluginCapabilities(ctx context.Context, req *csi.GetPluginCapabilitiesRequest) (*csi.GetPluginCapabilitiesResponse, error) {
	return &csi.GetPluginCapabilitiesResponse{
		Capabilities: []*csi.PluginCapability{
			// 如果我们需要动态创建卷，这里需要声明 CONTROLLER_SERVICE。
			// 但 MVP 我们只做静态挂载。
		},
	}, nil
}

// Probe 健康检查接口。
// K8s 会定期调用此方法确认插件是否存活。
// 返回成功(nil error)表示插件健康。
func (s *Service) Probe(ctx context.Context, req *csi.ProbeRequest) (*csi.ProbeResponse, error) {
	return &csi.ProbeResponse{}, nil
}
