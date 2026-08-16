# Zapna production composition

This override turns the retained V2-029 single-VM stack into the public
`zapna.shop` production deployment.

It deliberately keeps PostgreSQL, Kratos admin, OpenBao, SeaweedFS, ClamAV,
Docker, and Core's internal listener off host ports. Caddy is the only public
container and binds ports 80/443. Core, the operator dashboard, and the patched
SeaweedFS runtime are supplied as immutable registry digests and the host
deploys with `--no-build`.

Use the root-owned operator command:

```bash
sudo zapna deploy --env /srv/zapna/config/production.env
sudo zapna status
sudo zapna invite-owner
sudo zapna backup
sudo zapna restore gs://BUCKET/BACKUP/postgres.dump.enc
```

The first deployment may run with `ZAPNA_SCOPE_ENABLED=false`. After the owner
bootstrap returns the server-issued tenant, store, and outlet identifiers, add
all three IDs to the config, set `ZAPNA_SCOPE_ENABLED=true`, and rerun the same
deploy command. The database and volumes are retained.
