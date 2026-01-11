# Research: CSI Driver Implementation

**Context**: Building a Dual-Track CSI feature (Go MVP, then Rust).
**Goal**: Select libraries for Go MVP and determine approach for Rust.

## Decisions

### 1. Go Library Selection

**Decision**: Use `gocsi` + `container-storage-interface/spec`.

**Rationale**:

- `gocsi` (the "Go CSI" library) is the de-facto standard for reducing boilerplate in Go CSI drivers.
- It handles the gRPC server lifecycle, idempotency primitives, and logging.
- Consistent with "Maximum Community Leverage" principle.

**Alternatives Considered**:

- _Manual gRPC (grpc-go)_: Rejected for Go track. Too much boilerplate, violates Principle II.
- _kubernetes-csi/drivers_: Good for reference, but we are building a _new_ driver, not forking.

### 2. Rust Approach

**Decision**: Use `tonic` (gRPC) + `tokio` (Async Runtime).

**Rationale**:

- `tonic` is the standard Rust ecosystem choice for gRPC.
- Supports high performance and safety.
- Hand-rolling raw sockets for gRPC is "prohibitively complex" (invoking the exception in Principle III). "Hand-rolled" in this context means implementing the CSI _logic_ manually, not the HTTP/2 framing.

### 3. Volume Type (MVP)

**Decision**: Local Directories (HostPath).

**Rationale**:

- Easiest to verify without external cloud provider creds.
- Fits the "Iterative Implementation" principle.
- Can be tested on Kind or Minikube easily.

## Clarifications Resolved

- **Target Platform**: Linux (Standard for CSI/K8s).
- **Communication**: Unix Domain Surface (UDS) required for Kubelet <-> CSI interaction.
