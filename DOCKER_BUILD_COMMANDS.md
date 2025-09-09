# Multi-Architecture Docker Build Commands

## Prerequisites

1. **GitHub Personal Access Token**: Create one at https://github.com/settings/tokens
   - Required scopes: `write:packages`, `read:packages`

2. **Set environment variable**:
   ```bash
   export GITHUB_TOKEN=your_github_token_here
   ```

## Quick Build (Option 1: Use the script)

```bash
./build-multiarch.sh
```

## Manual Build (Option 2: Step by step)

### 1. Login to GHCR
```bash
echo $GITHUB_TOKEN | docker login ghcr.io -u thuanpham582002 --password-stdin
```

### 2. Build and Push Multi-Arch Image
```bash
# Get current commit and version
COMMIT_SHA=$(git rev-parse --short HEAD)
VERSION_TAG=$(git describe --tags --always --dirty)

# Build for both amd64 and arm64
docker buildx build \
    --platform linux/amd64,linux/arm64 \
    --build-arg goproxy="$(go env GOPROXY)" \
    -t ghcr.io/thuanpham582002/capk-manager:${COMMIT_SHA} \
    -t ghcr.io/thuanpham582002/capk-manager:${VERSION_TAG} \
    -t ghcr.io/thuanpham582002/capk-manager:latest \
    --push \
    -f Dockerfile \
    .
```

### 3. Verify the Multi-Arch Manifest
```bash
docker buildx imagetools inspect ghcr.io/thuanpham582002/capk-manager:${COMMIT_SHA}
```

## Current Build Info

- **Commit SHA**: `9fca73a`
- **Version**: `v0.1.10-9-g9fca73a-dirty`
- **Architectures**: `linux/amd64`, `linux/arm64`
- **Registry**: `ghcr.io/thuanpham582002/capk-manager`

## Expected Image Tags

After successful build, these images will be available:

- `ghcr.io/thuanpham582002/capk-manager:9fca73a`
- `ghcr.io/thuanpham582002/capk-manager:v0.1.10-9-g9fca73a-dirty`
- `ghcr.io/thuanpham582002/capk-manager:latest`

Each tag will support both `linux/amd64` and `linux/arm64` architectures.