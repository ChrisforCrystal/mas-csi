# Complexity Assessment: CSI Driver

## Executive Summary

**Go Implementation Size**: ~334 LoC
**Complexity Rating**: Low
**Recommendation**: Proceed with **Full Hand-Rolled Rust Implementation**.

## Analysis

The Go MVP verified that a functional CSI driver can be implemented with minimal code:

- **Identity Service**: Trivial (static responses).
- **Controller Service**: Mostly stubs (Unimplemented) for minimal HostPath.
- **Node Service**: Core logic involves directory creation and bind mounting.

## Rust Implementation Strategy

Given the low complexity, we should avoid heavy frameworks and build from first principles to maximize learning.

### tech Stack

- **Transport**: `tonic` (gRPC over HTTP/2).
- **Runtime**: `tokio` (Async/Await).
- **Protocol**: Generate Rust structs from standard CSI `.proto` files using `tonic-build`.
- **System Calls**: Use `std::process::Command` for `mount`/`umount` (safest for MVP) or `libc` crate for raw syscalls (advanced learning).

### Scope

1.  **Identity Service**: Full implementation.
2.  **Node Service**: Implement `NodePublishVolume` (Bind Mount) and `NodeUnpublishVolume`.
3.  **Controller Service**: Stub/Unimplemented (same as Go).

### Risks

- **Async/Sync Bridge**: Mounting is blocking. Needs `spawn_blocking` in `tokio`.
- **Error Handling**: Mapping OS errors to gRPC status codes correctly.

## Conclusion

The project is well-scoped for a "Hand-Rolled" Rust rewrite. It fits the "Dual-Track" strategy perfectly.
