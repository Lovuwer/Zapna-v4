FROM golang:1.26.4-bookworm@sha256:b305420a68d0f229d91eb3b3ed9e519fcf2cf5461da4bef997bf927e8c0bfd2b

WORKDIR /workspace/services/core
COPY services/core/go.mod services/core/go.sum ./
RUN go mod download
COPY services/core ./

CMD ["go", "test", "-tags=integration", "./internal/uploads", "./internal/jobs", "-run", "TestS3StorageIntegration|TestClamdIntegration|TestClamdSignatureFreshnessIntegration|TestUploadProcessProviderIntegration|TestV2029UploadWorker", "-count=1"]
