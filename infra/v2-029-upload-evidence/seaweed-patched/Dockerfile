# syntax=docker/dockerfile:1.7.1@sha256:a57df69d0ea827fb7266491f2813635de6f17269be881f696fbfdf2d83dda33e

ARG SOURCE_DATE_EPOCH=1779774085

FROM golang:1.25.9-bookworm@sha256:1a1408bf8d2d3077f9508880caf0e8bb0fde195fe3c890e7ea480dfb66dc7827 AS build

ARG SOURCE_DATE_EPOCH
ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    GOAMD64=v1 \
    GOTOOLCHAIN=local \
    GOPROXY=https://proxy.golang.org \
    GOSUMDB=sum.golang.org \
    SOURCE_DATE_EPOCH=${SOURCE_DATE_EPOCH}

ADD --checksum=sha256:d4ec97a7eda952296913fbfdcb3aefc62546fb80da7ad06f8e0c85f59474c6ed \
    https://codeload.github.com/seaweedfs/seaweedfs/tar.gz/1355c7a102194d6c461baf090eff50367b575afb \
    /tmp/seaweedfs.tar.gz

RUN mkdir -p /src /out \
    && tar -xzf /tmp/seaweedfs.tar.gz --strip-components=1 -C /src \
    && rm /tmp/seaweedfs.tar.gz

COPY postpolicy-prefix-auth.patch /tmp/postpolicy-prefix-auth.patch

WORKDIR /src

RUN printf '%s  %s\n' \
      '428972ea2b2529a659e0e74f3ddbafa691b3b1e717873d0fff0bf06e0a5fd258' \
      '/tmp/postpolicy-prefix-auth.patch' \
      | sha256sum -c - \
    && git apply --check --whitespace=error-all /tmp/postpolicy-prefix-auth.patch \
    && git apply --whitespace=error-all /tmp/postpolicy-prefix-auth.patch \
    && rm /tmp/postpolicy-prefix-auth.patch

RUN go mod download \
    && go mod verify \
    && go test ./weed/s3api \
      -run '^(TestZapnaPostPolicySignature(V4|V2)ObjectAuthorization|TestZapnaPutObjectByVersioningState(DefaultOverwritesCanonicalObject|SuspendedReplacesNullVersion|EnabledReturnsVersion))$' \
      -count=1 \
    && go test ./weed/s3api \
      -run '^(TestPostPolicy|TestPutObject)' \
      -count=1

RUN go build \
      -mod=readonly \
      -trimpath \
      -buildvcs=false \
      -ldflags '-buildid= -extldflags -static -X github.com/seaweedfs/seaweedfs/weed/util/version.COMMIT=1355c7a10-zapna-postpolicy-auth-v1' \
      -o /out/weed \
      ./weed \
    && /out/weed version

FROM chrislusf/seaweedfs:4.29@sha256:f16591b02e7a1d79dca57801405eec2c784711436edf65c0aa6394ef52800a3e

LABEL org.opencontainers.image.source="https://github.com/seaweedfs/seaweedfs" \
      org.opencontainers.image.revision="1355c7a102194d6c461baf090eff50367b575afb" \
      org.opencontainers.image.version="4.29-postpolicy-auth-v1" \
      org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.base.name="chrislusf/seaweedfs:4.29" \
      org.opencontainers.image.base.digest="sha256:f16591b02e7a1d79dca57801405eec2c784711436edf65c0aa6394ef52800a3e" \
      dev.zapna.patch.sha256="428972ea2b2529a659e0e74f3ddbafa691b3b1e717873d0fff0bf06e0a5fd258" \
      dev.zapna.source.archive.sha256="d4ec97a7eda952296913fbfdcb3aefc62546fb80da7ad06f8e0c85f59474c6ed"

COPY --from=build --chown=0:0 --chmod=0755 /out/weed /usr/bin/weed
