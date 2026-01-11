# CSI Contract

The interface is defined by the official CSI Protobuf specification.
We do not modify this contract but must implement it.

**Reference**: [CSI Spec v1.5.0](https://github.com/container-storage-interface/spec/blob/master/csi.proto)

## Implemented Services

### Identity Service

```protobuf
service Identity {
  rpc GetPluginInfo(GetPluginInfoRequest) returns (GetPluginInfoResponse) {}
  rpc GetPluginCapabilities(GetPluginCapabilitiesRequest) returns (GetPluginCapabilitiesResponse) {}
  rpc Probe(ProbeRequest) returns (ProbeResponse) {}
}
```

### Node Service

```protobuf
service Node {
  rpc NodeGetInfo(NodeGetInfoRequest) returns (NodeGetInfoResponse) {}
  rpc NodePublishVolume(NodePublishVolumeRequest) returns (NodePublishVolumeResponse) {}
  rpc NodeUnpublishVolume(NodeUnpublishVolumeRequest) returns (NodeUnpublishVolumeResponse) {}
  rpc NodeGetCapabilities(NodeGetCapabilitiesRequest) returns (NodeGetCapabilitiesResponse) {}
}
```

### Controller Service (Minimal/Fake for MVP)

```protobuf
service Controller {
  rpc CreateVolume(CreateVolumeRequest) returns (CreateVolumeResponse) {}
  rpc DeleteVolume(DeleteVolumeRequest) returns (DeleteVolumeResponse) {}
  rpc ValidateVolumeCapabilities(ValidateVolumeCapabilitiesRequest) returns (ValidateVolumeCapabilitiesResponse) {}
  // Others return UNIMPLEMENTED
}
```
