# Data Model: CSI Driver

Since CSI has a predefined data model in its Specification, we adopt it directly. This document maps our internal entities to the CSI Spec.

## Entities

### 1. Volume

Represents a provisioned storage unit.

- **ID**: `string` (Unique Volume ID)
- **Attributes**:
  - `path`: `string` (Absolute path on host)
  - `size`: `int64` (Capacity in bytes)
- **Lifecycle**: Created by Controller (or static), Published by Node.

### 2. Node

Represents the K8s node / Host machine.

- **ID**: `string` (Node ID, typically hostname or K8s Node UID)
- **Capabilities**: `STAGE_UNSTAGE_VOLUME`, `GET_VOLUME_STATS`.

### 3. Capability

Feature gates defined by CSI.

- **Service**: `CONTROLLER_SERVICE` / `VOLUME_ACCESSIBILITY_CONSTRAINTS`.
- **Validation**: Driver must report these in `GetPluginCapabilities`.

## Mappings to Go/Rust

- **Go**: Use `csi.Volume` struct from `container-storage-interface/spec`.
- **Rust**: Define `struct Volume` in `src/types.rs` mirroring the protobuf message.
