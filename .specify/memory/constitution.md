<!--
Sync Impact Report:
- Version Change: 1.1.0 -> 1.1.1 (Correction)
- Correction: Fixed project type from CNI (Network) to CSI (Storage) to match repo `mascsi`.
- Governance: Same as 1.1.0.
-->

# mascsi Constitution

## Core Principles

### I. Dual-Track Strategy (Go First, Rust Verification)

The project pursues two distinct goals with a specific sequencing:

1.  **Production Readiness (Go)**: Build a fully functional, standard-compliant CSI driver using Go and community ecosystem.
2.  **Skill Acquisition (Rust)**: Re-implement the solution in Rust to master the language and low-level details.

**Rule**: The Go version MUST be completed and verified first. The Rust version is a follow-up phase, conditional on a complexity assessment of the Go implementation.

### II. Maximum Community Leverage (Go Track)

For the Go implementation, do not reinvent the wheel.

- **MUST** utilize upstream libraries (e.g., `github.com/container-storage-interface/spec`, `github.com/kubernetes-csi/drivers`) wherever possible.
- Focus on stability, standard compliance, and speed of delivery.

### III. Hand-Rolled Implementation (Rust Track)

For the Rust implementation, the primary goal is education and deep understanding.

- **SHOULD** prefer "hand-rolled" implementations over abstracting libraries where safe, to maximize learning (e.g., manual gRPC/socket handling vs high-level wrappers, unless complexity is prohibitive).
- Optimization is a key technical goal, but learning is the primary driver.

### IV. Complexity-Gated Transition

Transition to the Rust track is not automatic.

- Upon checking off the Go MVP, a **Complexity Assessment** must be performed.
- If the logic is trivial, the Rust rewrite might be expanded to include advanced features.
- If the logic is overly complex, the Rust scope may be narrowed to specific critical paths.

### V. Test-Driven Verification

Verification is primary.

- Use `csi-sanity` and standard k8s tests.
- The Rust version MUST pass the same acceptance tests as the Go version (Functional Parity).
- Integration tests (using Kind or local namespaces) must run on every significant change.

## Technology Stack & Constraints

**Phase 1 (Production/Go)**

- **Language**: Go (Latest Stable)
- **Libraries**: `container-storage-interface/spec`, `kubernetes-csi` helpers.
- **Approach**: "Battery-included" (Use community libs widely).

**Phase 2 (Learning/Rust)**

- **Language**: Rust (Latest Stable)
- **Technology**: gRPC (TBD: tonic or similar).
- **Approach**: "Hand-crafted" (Minimize "magic" deps).
- **Condition**: Started only after Phase 1 completion and Complexity Review.

## Development Workflow

1.  **Design**: Update spec/plan before coding.
2.  **Test**: Write verification steps (automated or manual) in `task.md` or `plan.md`.
3.  **Implement**: Code the solution (Go first).
4.  **Verify**: Run tests and benchmarks.
5.  **Assess (Gate)**: Evaluate complexity before starting Rust track.

## Governance

This Constitution defines the non-negotiable rules for the `mascsi` project.

- **Supremacy**: These principles supersede other guidelines or preferences unless explicitly amended.
- **Amendments**: Changes to this document require a formal pull request/update with justification.
- **Compliance**: All artifacts (plans, specs, tasks) must align with these principles.

**Version**: 1.1.1 | **Ratified**: 2026-01-10 | **Last Amended**: 2026-01-11
