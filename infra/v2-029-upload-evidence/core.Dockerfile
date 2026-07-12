FROM golang:1.26.4-bookworm

WORKDIR /workspace/services/core
COPY services/core/go.mod services/core/go.sum ./
RUN go mod download
COPY services/core ./

CMD ["go", "test", "-tags=integration", "./internal/uploads", "./internal/jobs", "-run", "TestS3StorageIntegration|TestClamdIntegration|TestClamdSignatureFreshnessIntegration|TestUploadProcessProviderIntegration|TestV2029UploadWorker", "-count=1"]
