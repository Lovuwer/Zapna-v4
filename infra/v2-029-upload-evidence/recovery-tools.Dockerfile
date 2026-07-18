# syntax=docker/dockerfile:1.7
FROM golang:1.26.4-bookworm@sha256:b305420a68d0f229d91eb3b3ed9e519fcf2cf5461da4bef997bf927e8c0bfd2b AS recovery-build

WORKDIR /workspace/services/core
COPY services/core/go.mod services/core/go.sum ./
RUN --mount=type=cache,id=zapna-go-mod,target=/go/pkg/mod,sharing=locked \
  go mod download \
  && go mod verify
COPY services/core ./
RUN --mount=type=cache,id=zapna-go-mod,target=/go/pkg/mod,sharing=locked \
  --mount=type=cache,id=zapna-go-build,target=/root/.cache/go-build,sharing=locked \
  CGO_ENABLED=0 go build -trimpath -o /out/upload-recovery ./cmd/upload-recovery

FROM postgres:16.8-bookworm@sha256:e75c0253ec375a157657c75bbb1705a8bbdd844d5f258973f9e3eb33cfcd9e33 AS postgres-client
FROM quay.io/openbao/openbao:2.5.5@sha256:e59b4c73cfce6875363d25548222819433c6ce0af9c6d3ec9ede220e905723f9 AS openbao-client
FROM node:22.16.0-bookworm-slim@sha256:048ed02c5fd52e86fda6fbd2f6a76cf0d4492fd6c6fee9e2c463ed5108da0e34

ADD --checksum=sha256:680838f19d67151adba227e1570cdd8af12c19cf1735783ed1ba928bc41f363d \
  https://github.com/restic/restic/releases/download/v0.18.1/restic_0.18.1_linux_amd64.bz2 /tmp/restic.bz2
ADD --checksum=sha256:bdc69c09cbdd6cf8b1f333d372a1f58247b3a33146406333e30c0f26e8f51377 \
  https://github.com/FiloSottile/age/releases/download/v1.3.1/age-v1.3.1-linux-amd64.tar.gz /tmp/age.tar.gz

RUN apt-get update \
  && apt-get install --yes --no-install-recommends bzip2 ca-certificates curl libreadline8 \
  && bzip2 -dc /tmp/restic.bz2 > /usr/local/bin/restic \
  && tar -xzf /tmp/age.tar.gz -C /tmp \
  && install -m 0555 /tmp/age/age /usr/local/bin/age \
  && chmod 0555 /usr/local/bin/restic \
  && restic version | grep -F 'restic 0.18.1 ' \
  && test "$(age --version)" = 'v1.3.1' \
  && rm -rf /tmp/restic.bz2 /tmp/age.tar.gz /tmp/age /var/lib/apt/lists/*

COPY --from=postgres-client /usr/lib/postgresql/16/bin/pg_dump /usr/local/bin/pg_dump
COPY --from=postgres-client /usr/lib/postgresql/16/bin/pg_restore /usr/local/bin/pg_restore
COPY --from=postgres-client /usr/lib/postgresql/16/bin/psql /usr/local/bin/psql
COPY --from=postgres-client /usr/lib/x86_64-linux-gnu/libpq.so.5 /usr/lib/x86_64-linux-gnu/libpq.so.5
COPY --from=openbao-client /bin/bao /usr/local/bin/bao
COPY --from=recovery-build /out/upload-recovery /usr/local/bin/upload-recovery

WORKDIR /workspace
COPY --chown=node:node scripts/v2-029/upload-backup.ts scripts/v2-029/upload-rc-external-paths.ts scripts/v2-029/upload-rc-process.ts scripts/v2-029/upload-release-producer-session.ts scripts/v2-029/upload-unique-json.ts /workspace/scripts/v2-029/
COPY --chown=node:node infra/v2-029-upload-evidence/openbao/operator-command.sh /openbao/config/operator-command.sh
COPY --chown=node:node infra/v2-029-upload-evidence/openbao/provision-policy.hcl infra/v2-029-upload-evidence/openbao/transit-policy.hcl infra/v2-029-upload-evidence/openbao/recovery-openbao.hcl /openbao/config/
RUN install -d -o node -g node -m 0700 /openbao/file \
  && chmod 0555 /usr/local/bin/upload-recovery /usr/local/bin/pg_dump /usr/local/bin/pg_restore \
    /usr/local/bin/psql /usr/local/bin/bao /openbao/config/operator-command.sh \
  && pg_dump --version | grep -F 'pg_dump (PostgreSQL) 16.8' \
  && pg_restore --version | grep -F 'pg_restore (PostgreSQL) 16.8' \
  && psql --version | grep -F 'psql (PostgreSQL) 16.8' \
  && bao version | grep -F 'v2.5.5' \
  && /usr/local/bin/upload-recovery >/dev/null 2>&1; test "$?" = 2
USER 1000:1000

ENTRYPOINT ["node", "--experimental-strip-types", "/workspace/scripts/v2-029/upload-backup.ts"]
