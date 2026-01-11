# Quickstart: CSI Driver Development

## Prerequisites

- **Go**: 1.25+
- **Rust**: 1.83+
- **Protoc**: Protocol Buffers Compiler
- **Docker**: For building images
- **Kind**: For local K8s cluster

## Go Track (Phase 1)

1. **Build**:

   ```bash
   cd cmd/mascsi-go
   go build -o mascsi-go main.go
   ```

2. **Test (Sanity)**:

   ```bash
   # Start driver in background
   ./mascsi-go --endpoint unix:///tmp/csi.sock &
   pid=$!
   # Run sanity
   csi-sanity --gocsi.endpoint unix:///tmp/csi.sock
   kill $pid
   ```

3. **Deploy to Kind**:
   ```bash
   # Build Image
   docker build -t mascsi:dev .
   # Load to Kind
   kind load docker-image mascsi:dev
   # Deploy
   kubectl apply -f deploy/kubernetes/
   ```

## Rust Track (Phase 2)

1. **Build**:

   ```bash
   cargo build --release
   ```

2. **Swap Agent**:
   Update DaemonSet to use `mascsi:rust-dev` image where binary is the Rust version.
