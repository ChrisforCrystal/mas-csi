package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc"

	csiservice "mascsi/pkg/csi"
)

func main() {
	var (
		endpoint string
		nodeID   string
	)

	// 1. 解析命令行参数
	// endpoint: CSI 驱动监听的地址，通常是 unix domain socket，例如 unix:///var/lib/kubelet/plugins/.../csi.sock
	flag.StringVar(&endpoint, "endpoint", "unix:///tmp/csi.sock", "CSI Endpoint")
	// nodeid: 当前节点的唯一标识。K8s 会通过 Downward API 传入，或者自动获取主机名。
	flag.StringVar(&nodeID, "nodeid", "", "Node ID")
	flag.Parse()

	// 2. 确定 Node ID
	// 如果启动参数没传 nodeid，就兜底使用主机名 (Hostname)。
	// 在 CSI Node 服务中，NodeID 是必须的，Controller 需要知道把卷挂给谁。
	if nodeID == "" {
		hostname, err := os.Hostname()
		if err != nil {
			fmt.Printf("Failed to get hostname: %v\n", err)
			os.Exit(1)
		}
		nodeID = hostname
	}

	// 3. 解析 Endpoint 协议和地址
	// parseEndpoint 会把 "unix:///tmp/csi.sock" 拆解为:
	// proto = "unix"
	// addr  = "/tmp/csi.sock"
	// 如果是 "tcp://127.0.0.1:10000"，则 proto="tcp", addr="127.0.0.1:10000"
	proto, addr, err := parseEndpoint(endpoint)
	if err != nil {
		fmt.Printf("Invalid endpoint: %v\n", err)
		os.Exit(1)
	}

	// 4. 清理旧 Socket 文件 (仅针对 Unix Socket)
	// 如果 Socket 文件已经存在，net.Listen 会报错 "address already in use"。
	// 所以启动前必须先 unlink 掉旧文件，确保干净启动。
	if proto == "unix" {
		if err := os.Remove(addr); err != nil && !os.IsNotExist(err) {
			fmt.Printf("Failed to remove existing socket: %v\n", err)
			os.Exit(1)
		}
	}

	// 5. 创建网络监听器 (Listener)
	// 此时会在文件系统上创建 .sock 文件
	listener, err := net.Listen(proto, addr)
	if err != nil {
		fmt.Printf("Failed to listen: %v\n", err)
		os.Exit(1)
	}

	// 6. 创建 gRPC 服务器
	// 并没有使用复杂的拦截器，完全原生。
	server := grpc.NewServer()
	
	// 初始化我们的业务逻辑服务 (pkg/csi/identity.go, node.go, controller.go)
	// 这个 svc 实现了 CSI 的所有接口
	svc := csiservice.New(nodeID)

	// 7. 注册 CSI 服务到 gRPC Server
	// 下面展示了这三行代码背后的路由映射关系：

	// 映射到: IdentityServer 接口实现 -> pkg/csi/identity.go
	// - /csi.v1.Identity/GetPluginInfo       -> svc.GetPluginInfo()
	// - /csi.v1.Identity/GetPluginCapabilities -> svc.GetPluginCapabilities()
	// - /csi.v1.Identity/Probe               -> svc.Probe()
	csi.RegisterIdentityServer(server, svc)

	// 映射到: NodeServer 接口实现 -> pkg/csi/node.go
	// - /csi.v1.Node/NodePublishVolume       -> svc.NodePublishVolume()   (挂载核心)
	// - /csi.v1.Node/NodeUnpublishVolume     -> svc.NodeUnpublishVolume() (卸载核心)
	// - /csi.v1.Node/NodeGetCapabilities     -> svc.NodeGetCapabilities()
	// - ... 其他 Node 方法 (如 NodeStageVolume) 也会路由过去
	csi.RegisterNodeServer(server, svc)

	// 映射到: ControllerServer 接口实现 -> pkg/csi/controller.go
	// - /csi.v1.Controller/CreateVolume      -> svc.CreateVolume() (MVP未实现)
	// - /csi.v1.Controller/DeleteVolume      -> svc.DeleteVolume() (MVP未实现)
	// - ... 及其他 Controller 方法
	csi.RegisterControllerServer(server, svc)

	// 8. 开始服务
	// 阻塞运行，直到进程被杀。
	fmt.Printf("Listening for connections on %s\n", endpoint)
	if err := server.Serve(listener); err != nil {
		fmt.Printf("Failed to serve: %v\n", err)
		os.Exit(1)
	}
}

func parseEndpoint(endpoint string) (string, string, error) {
	if strings.HasPrefix(endpoint, "unix://") {
		return "unix", strings.TrimPrefix(endpoint, "unix://"), nil
	}
	if strings.HasPrefix(endpoint, "tcp://") {
		return "tcp", strings.TrimPrefix(endpoint, "tcp://"), nil
	}
	return "", "", fmt.Errorf("invalid endpoint format")
}
