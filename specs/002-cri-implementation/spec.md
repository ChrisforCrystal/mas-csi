# Feature Specification: CRI Implementation (Shim)

**Feature Branch**: `002-cri-implementation`
**Status**: Draft
**Input**: User pivoted from CSI to learn CRI implementation details.

## User Scenarios & Testing

### User Story 1 - Basic CRI Shim (MVP) (Priority: P1)

As a Kubernetes Developer, I want to implement a minimal CRI Shim that can register with the Kubelet and handle basic lifecycle events, so that I can understand how Kubelet enforces container management.

**Why this priority**: Core learning objective. Kubelet cannot work without a valid CRI endpoint.

**Independent Test**:

- `crictl` can connect to our shim.
- `crictl version` returns our shim's version.
- `critest` (CRI Validation Suite) validation test suite (partial pass).

**Acceptance Scenarios**:

1. **Given** a started CRI Shim listening on a unix socket,
   **When** I run `crictl --runtime-endpoint unix:///path/to.sock version`,
   **Then** I should see "MasCRI Shim v0.1.0".

2. **Given** a started CRI Shim,
   **When** Kubelet starts with `--container-runtime-endpoint`,
   **Then** Kubelet logs should show successful connection (Node Ready conditions may vary based on implementation depth).

---

### User Story 2 - Pod Sandbox Lifecycle (Priority: P2)

I want the shim to handle `RunPodSandbox` and `StopPodSandbox` calls, effectively reserving "resources" (or just mocking them) for a Pod.

**Acceptance Scenarios**:

1. **Given** a running shim,
   **When** I run `crictl runp sandbox-config.json`,
   **Then** the shim returns a Sandbox ID, and `crictl pods` lists it as "Ready".

---

## Requirements

### Functional Requirements

- **FR-001**: System MUST implement the gRPC `RuntimeService` interface defined by k8s.io/cri-api.
- **FR-002**: System MUST implement the gRPC `ImageService` interface (can be stubbed initially).
- **FR-003**: System MUST listen on a Unix Domain Socket (e.g., `/tmp/mascri.sock`).
- **FR-004**: System MUST handle `Version`, `Status`, `RunPodSandbox`, `StopPodSandbox`, `RemovePodSandbox`.
- **FR-005**: (Stretch) System SHOULD invoke `runc` or simply log actions to simulate container creation.

### Key Entities

- **Sandbox**: Represents a K8s Pod (namespaces, cgroups wrapper).
- **Container**: Represents an application container inside a Sandbox.
- **Image**: Container image metadata.

## Success Criteria

### Measurable Outcomes

- **SC-001**: `crictl version` succeeds against the local socket.
- **SC-002**: `crictl pods` shows creating/listing sandboxes works (even if mocked).
- **SC-003**: Code structure clearly separates "RuntimeService" and "ImageService".
