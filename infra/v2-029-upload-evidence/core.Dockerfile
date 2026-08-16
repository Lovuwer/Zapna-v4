FROM golang:1.26.4-bookworm@sha256:b305420a68d0f229d91eb3b3ed9e519fcf2cf5461da4bef997bf927e8c0bfd2b

WORKDIR /workspace/services/core
COPY services/core/go.mod services/core/go.sum ./
RUN go mod download
COPY --chown=1000:1000 services/core ./
COPY --chmod=0555 infra/v2-029-upload-evidence/run-core-tests.sh /usr/local/bin/run-core-tests.sh
COPY --chmod=0555 infra/v2-029-upload-evidence/run-s3-tests.sh /usr/local/bin/run-s3-tests.sh
COPY --chmod=0555 infra/v2-029-upload-evidence/run-core-service.sh /usr/local/bin/run-core-service.sh
COPY --chmod=0555 infra/v2-029-upload-evidence/run-core-migrate.sh /usr/local/bin/run-core-migrate.sh
COPY --chmod=0555 infra/v2-029-upload-evidence/run-cache-candidate.sh /usr/local/bin/run-cache-candidate.sh
COPY --chmod=0555 infra/v2-029-upload-evidence/run-rollback-drill.sh /usr/local/bin/run-rollback-drill.sh
COPY --chmod=0555 infra/v2-029-upload-evidence/run-staff-provision.sh /usr/local/bin/run-staff-provision.sh
COPY --chmod=0555 infra/zapna-production/run-owner-invite.sh /usr/local/bin/run-owner-invite.sh
COPY --chmod=0444 infra/v2-029-upload-evidence/lib/file-secret.lib /usr/local/lib/zapna-file-secret.lib
COPY --chmod=0444 infra/v2-029-upload-evidence/lib/provider-environment.lib /usr/local/lib/zapna-provider-environment.lib
COPY --chmod=0444 infra/v2-029-upload-evidence/lib/core-runtime-environment.lib /usr/local/lib/zapna-core-runtime-environment.lib
RUN go build -o /usr/local/bin/upload-storage-provision ./cmd/upload-storage-provision
RUN go build -o /usr/local/bin/core-migrate ./cmd/core-migrate
RUN go build -o /usr/local/bin/core-db-authority ./cmd/core-db-authority
RUN go build -o /usr/local/bin/upload-cache-candidate ./cmd/upload-cache-candidate
RUN go build -o /usr/local/bin/upload-rollback-drill ./cmd/upload-rollback-drill
RUN go build -o /usr/local/bin/staff-provision ./cmd/staff-provision
RUN go build -o /usr/local/bin/owner-invite ./cmd/owner-invite
RUN go build -o /usr/local/bin/core ./cmd/core
RUN install -d -m 0700 -o 1000 -g 1000 /run/zapna-migration-evidence/implementation

CMD ["go", "test", "-tags=integration", "./internal/uploads", "./internal/jobs", "-run", "TestS3StorageIntegration|TestClamdIntegration|TestClamdSignatureFreshnessIntegration|TestUploadProcessProviderIntegration|TestV2029UploadWorker", "-count=1"]
