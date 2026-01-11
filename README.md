# mascsi: Dual-Track CSI Driver

**mascsi** (Mas All Some CSI) is a learning project implementing a Kubernetes CSI driver for HostPath storage.

## Project Strategy

1.  **Go Track (MVP)**: A production-ready reference implementation using standard libraries.
2.  **Rust Track (Learning)**: A "hand-rolled" re-implementation using `tonic` & `tokio` to master Rust systems programming.

## Status

- [x] **Go MVP**: Implemented & Verified (Identity/Node Services).
- [ ] **Rust Driver**: Planned (Next Phase).

## Project Structure

- `cmd/mascsi-go`: Go entrypoint.
- `pkg/csi`: Go CSI Service implementations.
- `mascsi-rs`: Rust crate (Work in Progress).
- `specs/`: Detailed design and task tracking.

## Usage

See [VERIFICATION.md](VERIFICATION.md) for build and test instructions.
