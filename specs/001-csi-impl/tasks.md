---
description: "Tasks for CSI Driver (Dual-Track: Go MVP & Rust)"
---

# Tasks: CSI Driver Implementation

**Input**: Design documents from `/specs/001-csi-impl/`
**Prerequisites**: plan.md, spec.md, data-model.md, contracts/

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Initialize repo, standard directories, and setup dual-language environment.

- [x] T001 Create project directories (cmd/mascsi-go, pkg/, mascsi-rs/)
- [x] T002 Initialize Go Module `go.mod` with dependencies (gocsi)
- [x] T003 Initialize Rust Workspace and `mascsi-rs` crate (tonic, tokio)
- [x] T004 Copy `quickstart.md` to Repo Root as `README.md` for developer guide

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core definitions required by both implementations.

- [x] T005 Create Makefile with build targets (`build-go`, `build-rust`, `test-sanity`)
- [x] T006 Define deploy manifests (DaemonSet, CSIDriver, StorageClass) in `deploy/kubernetes/`
- [x] T007 Create Dockerfile.go for Go MVP image
- [ ] T008 create Dockerfile.rust for Rust Learning image

---

## Phase 3: User Story 1 - Go CSI Driver (MVP) (Priority: P1)

**Goal**: Production-ready, standard-compliant CSI driver using `gocsi`.
**Independent Test**: `csi-sanity` passes against the Go driver.

### Implementation

- [x] T009 [US1] Create Identity Service with `gocsi` in `pkg/csi/identity.go`
- [x] T010 [US1] Create Node Service (HostPath logic) in `pkg/csi/node.go`
- [x] T011 [US1] Create Controller Service (Stub) in `pkg/csi/controller.go`
- [x] T012 [US1] Implement Main entrypoint wiring `gocsi` provider in `cmd/mascsi-go/main.go`
- [x] T013 [US1] Verify Go driver with `make test-sanity` (manual check)

**Checkpoint**: Go MVP complete. Ready for Deployment.

---

## Phase 4: User Story 3 - Complexity Assessment (Priority: P1 - Gate)

**Goal**: Evaluate Go implementation to scope Rust work.

- [x] T014 [US3] Analyze Go codebase complexity (LOC, call graph)
- [x] T015 [US3] Create `complexity-report.md` with recommendation for Rust scope
- [x] T016 [US3] Update `tasks.md` (Self) if Rust scope needs adjustment based on report

**Checkpoint**: Rust Scope Finalized.

---

## Phase 5: User Story 2 - Rust CSI Driver (Learning) (Priority: P2)

**Goal**: Re-implement logic in Rust for learning.
**Independent Test**: `csi-sanity` passes against the Rust driver.

### Implementation

- [-] T017 [US2] Define gRPC Service Traits (using `tonic`) in `mascsi-rs/src/csi_proto.rs`
- [-] T018 [US2] Implement Identity Service in `mascsi-rs/src/identity.rs`
- [-] T019 [US2] Implement Node Service (Manual FS ops) in `mascsi-rs/src/node.rs`
- [-] T020 [US2] Implement Controller Service (Stub) in `mascsi-rs/src/controller.rs`
- [-] T021 [US2] Implement Main Server loop in `mascsi-rs/src/main.rs`
- [-] T022 [US2] Verify Rust driver with `make test-sanity` (using rust binary)

**Note**: Rust implementation cancelled to focus on CRI (Container Runtime Interface).

---

## Phase 6: Polish & Cross-Cutting Concerns

- [-] T023 Document performance differences in `benchmarks.md`
- [x] T024 Finalize `README.md` with usage instructions for both modes

---

## Dependencies & Execution Order

1. **Setup & Foundation** (T001-T008) must complete first.
2. **Go MVP** (US1) must complete before **Complexity Assessment** (US3).
3. **Complexity Assessment** (US3) blocks **Rust Driver** (US2) start.
4. **Rust Driver** (US2) is the final learning phase.
