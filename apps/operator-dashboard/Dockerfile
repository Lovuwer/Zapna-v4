FROM node:22.16.0-bookworm-slim@sha256:048ed02c5fd52e86fda6fbd2f6a76cf0d4492fd6c6fee9e2c463ed5108da0e34 AS build

ENV CI=1 \
    NEXT_TELEMETRY_DISABLED=1 \
    PNPM_HOME=/pnpm
ENV PATH="${PNPM_HOME}:${PATH}"

WORKDIR /workspace
RUN corepack enable
COPY . .
RUN corepack pnpm install --frozen-lockfile
RUN corepack pnpm --filter @zapna/operator-dashboard build

FROM node:22.16.0-bookworm-slim@sha256:048ed02c5fd52e86fda6fbd2f6a76cf0d4492fd6c6fee9e2c463ed5108da0e34 AS runtime

ENV HOSTNAME=0.0.0.0 \
    NODE_ENV=production \
    NEXT_TELEMETRY_DISABLED=1 \
    PORT=3000

RUN groupadd --system --gid 1001 zapna \
    && useradd --system --uid 1001 --gid zapna --home-dir /app zapna

WORKDIR /app
COPY --from=build --chown=zapna:zapna /workspace/apps/operator-dashboard/.next/standalone ./
COPY --from=build --chown=zapna:zapna /workspace/apps/operator-dashboard/.next/static ./apps/operator-dashboard/.next/static

USER zapna
EXPOSE 3000
CMD ["node", "apps/operator-dashboard/server.js"]
