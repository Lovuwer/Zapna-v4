FROM golang:1.26.4-bookworm

WORKDIR /workspace/services/core
COPY services/core/go.mod services/core/go.sum ./
RUN go mod download
COPY services/core ./

CMD ["go", "test", "-tags=integration", "./internal/uploads", "-run", "TestS3StorageIntegration", "-count=1"]
