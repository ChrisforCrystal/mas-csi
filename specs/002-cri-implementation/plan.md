# Implementation Plan - CRI Shim (Go)

**Goal**: Implement a basic Container Runtime Interface (CRI) Shim in Go that satisfies `crictl` validation.

## Technical Context

- **Protobuf**: `k8s.io/cri-api/pkg/apis/runtime/v1`
- **Language**: Go 1.25+
- **Tooling**: `crictl`, `critest`
- **Architecture**:
  - `cmd/mascri/`: Main entrypoint
  - `pkg/cri/server/`: gRPC Server Implementation
  - `pkg/cri/store/`: In-memory state for Sandboxes/Containers

## Proposed Changes

### Project Structure

#### [NEW] [mascri](file:///Users/jiwn2/dev/masallsome/mascsi/cmd/mascri)

- New executable entrypoint for the CRI shim.

#### [NEW] [cri-server](file:///Users/jiwn2/dev/masallsome/mascsi/pkg/cri/server)

- Implementation of `RuntimeServiceServer` and `ImageServiceServer`.

## Verification Plan

### Automated Tests

- `go test ./pkg/cri/...` (Unit tests)
- `crictl` manual verification script.

### Manual Verification

1. Start `mascri` socket.
2. Run `crictl config` to point to socket.
3. Run `crictl version`.
4. Run `crictl runp`.
