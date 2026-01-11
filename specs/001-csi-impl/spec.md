# Feature Specification: CSI Driver Implementation

**Feature Branch**: `001-csi-impl`
**Created**: 2026-01-11
**Status**: Draft
**Input**: User description: "Specify CSI Feature" (Dual-Track: Go MVP then Rust)

## User Scenarios & Testing _(mandatory)_

### User Story 1 - Go CSI Driver (MVP) (Priority: P1)

As a cluster administrator, I want to deploy a CSI driver written in Go that manages local volumes, so that I can provide persistent storage to Pods using standard Kubernetes primitives.

**Why this priority**: Correctness and community compliance (using standard Go libraries) is the first milestone (Phase 1).

**Independent Test**: Deploy the Go driver manifest. Create a `StorageClass` and a `PVC`. Launch a Pod usage the PVC. Verify data persistence across Pod restarts.

**Acceptance Scenarios**:

1. **Given** a Kubernetes cluster with the Go CSI driver deployed, **When** I create a PVC and a Pod using it, **Then** the volume is successfully mounted at the specified path.
2. **Given** a running Pod with a mounted volume, **When** I write data to the volume and restart the Pod, **Then** the data persists and is readable.
3. **Given** a PV/PVC pair, **When** I delete the PVC (and ReclaimPolicy is Delete), **Then** the underlying volume resource is cleaned up (or simulated cleanup for HostPath).

---

### User Story 2 - Rust CSI Driver (Learning & Optimization) (Priority: P2)

As a developer, I want to replace the Go CSI driver with a Rust implementation that provides the same gRPC interface, so that I can learn low-level system programming and potentially optimize performance.

**Why this priority**: Phase 2 of the Dual-Track strategy. Conditional on Go completion and Complexity Assessment.

**Independent Test**: Swap the Go binary for the Rust binary in the DaemonSet/Deployment. Run the same PVC/Pod tests as Story 1.

**Acceptance Scenarios**:

1. **Given** the Rust CSI driver deployed (replacing Go), **When** I run the standard `csi-sanity` test suite, **Then** it passes all applicable tests with identical or better results than the Go version.
2. **Given** a Pod attempting to mount a volume, **When** the Rust driver receives the `NodePublishVolume` call, **Then** it successfully performs the mount syscalls (or equivalent) without crashing.

---

### User Story 3 - Complexity Assessment (Priority: P1 - Gate)

As a project lead, I want to assess the complexity of the Go implementation before starting the Rust port, so that I can decide whether to implement a full eBPF-enhanced driver or a simple direct port.

**Why this priority**: Required by Constitution to scope the Rust work correctly.

**Independent Test**: Produce a comparison document/artifact.

**Acceptance Scenarios**:

1. **Given** the completed Go source code, **When** I run a complexity analysis (LOC, dependency graph), **Then** I produce a recommendation (Full Port vs. Partial Port).

---

## Requirements _(mandatory)_

### Functional Requirements

- **FR-001**: System MUST implement the **Identity Service** RPCs (`GetPluginInfo`, `GetPluginCapabilities`, `Probe`) adhering to the CSI 1.x specification.
- **FR-002**: System MUST implement the **Node Service** RPCs (`NodePublishVolume`, `NodeUnpublishVolume`, `NodeGetInfo`, `NodeGetCapabilities`) to handle volume mounting/unmounting on the host.
- **FR-003**: System MUST implement basic **Controller Service** RPCs (`CreateVolume`, `DeleteVolume`, `ControllerGetCapabilities`) OR explicitly return `UNIMPLEMENTED` if supporting only pre-provisioned/ephemeral volumes for the MVP.
  - _Assumption_: MVP will target "HostPath" or simple local directory management.
- **FR-004**: The Go implementation MUST utilize `github.com/container-storage-interface/spec` and common boilerplate libraries to ensure standard compliance.
- **FR-005**: The Rust implementation MUST avoid high-level frameworks where possible (as per "Hand-Rolled" principle) but MUST maintain wire-compatibility (gRPC over UDS).
- **FR-006**: Both implementations MUST support standard "Ephemeral" volume lifecycle (Pod creation triggers mount, deletion triggers unmount).

### Key Entities

- **Volume**: Represents a directory on the host node. Identified by a VolumeID (string).
- **Node**: The host machine where the driver runs. Identified by NodeID.

## Success Criteria _(mandatory)_

### Measurable Outcomes

- **SC-001**: The Go driver passes 100% of the `csi-sanity` test suite (focusing on Node/Identity tests).
- **SC-002**: The Rust driver passes 100% of the same `csi-sanity` tests.
- **SC-003**: Volume mount latency (P99) for the Rust version is within 110% of (or faster than) the Go version.
- **SC-004**: Zero distinct "Identity" failures between the two implementations (functional parity).
