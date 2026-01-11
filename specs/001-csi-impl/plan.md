# Implementation Plan: CSI Driver

**Branch**: `001-csi-impl` | **Date**: 2026-01-11 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `specs/001-csi-impl/spec.md`

## Summary

Implement a CSI driver for "HostPath" local volumes using a Dual-Track strategy:

1.  **Go MVP**: Standard `gocsi` based implementation for production-readiness/baseline.
2.  **Rust Port**: `tonic`-based implementation for learning, conditional on completion of Go MVP.

## Technical Context

**Language/Version**:

- Go 1.25+ (MVP)
- Rust 1.83+ (Learning Track)
  **Primary Dependencies**:
- Go: `github.com/rexray/gocsi`, `google.golang.org/grpc`
- Rust: `tonic`, `tokio`, `serde`
  **Storage**: Local Filesystem (HostPath)
  **Testing**: `csi-sanity` (Standard Compliance test suite), `kind` (Integration)
  **Target Platform**: Linux (x86_64/arm64)
  **Project Type**: System Daemon (CSI Driver)

## Constitution Check

_GATE: Must pass before Phase 0 research. Re-check after Phase 1 design._

- [x] **Dual-Track Strategy**: Plan explicitly separates Go (Phase 1) and Rust (Phase 2).
- [x] **Maximum Community Leverage**: Go track uses `gocsi`.
- [x] **Hand-Rolled Implementation**: Rust track uses `tonic` but implements logic manually.
- [x] **Complexity-Gated**: Plan includes a "Complexity Assessment" task between phases.
- [x] **Test-Driven Verification**: Includes `csi-sanity` tasks.

## Project Structure

### Documentation (this feature)

```text
specs/001-csi-impl/
├── plan.md              # This file
├── research.md          # Technology decisions
├── data-model.md        # Entities (Volume, Node)
├── quickstart.md        # How to build/deploy
├── contracts/           # CSI Stub or Proto refs
└── tasks.md             # Execution tasks
```

### Source Code (repository root)

```text
# Go Track (MVP)
cmd/
  mascsi-go/             # Main entrypoint for Go driver
pkg/
  csi/                   # CSI Service Implementations (Identity, Node, Controller)
  provider/              # Logic for HostPath management

# Rust Track (Phase 2)
mascsi-rs/               # Rust crate (Cargo workspace member)
  src/
    main.rs
    csi_service.rs
    hostpath.rs
  Cargo.toml

# Deployment
deploy/
  kubernetes/            # Manifests (DaemonSet, CSIDriver, StorageClass)
```

**Structure Decision**: Hybrid structure to accommodate both languages side-by-side (Go in standard strict layout, Rust in a crate subdirectory or root depending on workspace pref - putting in `mascsi-rs` or similar top-level dir).

## Complexity Tracking

| Violation     | Why Needed       | Simpler Alternative Rejected Because                               |
| ------------- | ---------------- | ------------------------------------------------------------------ |
| Dual-Language | Educational Goal | Single language doesn't meet "Rust Learning" objective.            |
| HostPath Only | MVP Constraints  | Cloud volumes require credentials/infra not present for local dev. |

## Verification Plan

### Automated Tests

- **Sanity Checks**: Run `csi-sanity --gocsi.endpoint=unix:///tmp/csi.sock`.
  - Command: `make test-sanity` (wraps csi-sanity tool).
- **Unit Tests**:
  - Go: `go test ./...`
  - Rust: `cargo test`

### Manual Verification

1. **Deploy**: `kubectl apply -f deploy/kubernetes/`
2. **Create PVC**: `kubectl apply -f deploy/examples/pvc.yaml`
3. **Use PVC**: `kubectl apply -f deploy/examples/pod.yaml`
4. **Inspect**: `kubectl exec -it app -- sh -c 'echo "hello" > /data/file'` -> Restart Pod -> Check file.
