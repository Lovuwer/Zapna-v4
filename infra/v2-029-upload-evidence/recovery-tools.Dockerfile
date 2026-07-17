# syntax=docker/dockerfile:1.7
FROM node:22.16.0-bookworm-slim@sha256:048ed02c5fd52e86fda6fbd2f6a76cf0d4492fd6c6fee9e2c463ed5108da0e34

ADD --checksum=sha256:680838f19d67151adba227e1570cdd8af12c19cf1735783ed1ba928bc41f363d \
  https://github.com/restic/restic/releases/download/v0.18.1/restic_0.18.1_linux_amd64.bz2 /tmp/restic.bz2
ADD --checksum=sha256:bdc69c09cbdd6cf8b1f333d372a1f58247b3a33146406333e30c0f26e8f51377 \
  https://github.com/FiloSottile/age/releases/download/v1.3.1/age-v1.3.1-linux-amd64.tar.gz /tmp/age.tar.gz

RUN apt-get update \
  && apt-get install --yes --no-install-recommends bzip2 ca-certificates \
  && bzip2 -dc /tmp/restic.bz2 > /usr/local/bin/restic \
  && tar -xzf /tmp/age.tar.gz -C /tmp \
  && install -m 0555 /tmp/age/age /usr/local/bin/age \
  && chmod 0555 /usr/local/bin/restic \
  && restic version | grep -F 'restic 0.18.1 ' \
  && test "$(age --version)" = 'v1.3.1' \
  && rm -rf /tmp/restic.bz2 /tmp/age.tar.gz /tmp/age /var/lib/apt/lists/*

WORKDIR /workspace
COPY --chown=node:node scripts/v2-029/upload-backup.ts scripts/v2-029/upload-rc-external-paths.ts scripts/v2-029/upload-rc-process.ts /workspace/scripts/v2-029/
USER 1000:1000

ENTRYPOINT ["node", "--experimental-strip-types", "/workspace/scripts/v2-029/upload-backup.ts"]
