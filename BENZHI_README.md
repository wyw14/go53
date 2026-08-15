# Mail scheduling

This repository provides a runnable Go component for mail scheduling, including domain values, storage, policy, lifecycle, export, and batch processing.

## Build and verify

```bash
docker buildx build --platform linux/amd64 -f benzhi.Dockerfile -t mailqueue:amd64 --load .
docker buildx build --platform linux/arm64 -f benzhi.Dockerfile -t mailqueue:arm64 --load .
docker run --rm --platform linux/amd64 mailqueue:amd64 bash -c "go build ./... && go test ./... && go vet ./..."
```

Run the demo with `go run ./cmd/demo`.
