import assert from "node:assert/strict";
import {
  chmodSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  symlinkSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { spawnSync } from "node:child_process";
import test from "node:test";

const zapna = readFileSync(new URL("../bin/zapna", import.meta.url), "utf8");
const provision = readFileSync(new URL("../gcp/provision-production.sh", import.meta.url), "utf8");
const provisionWindows = readFileSync(
  new URL("../gcp/provision-production.ps1", import.meta.url),
  "utf8"
);
const backup = readFileSync(new URL("../lib/backup.sh", import.meta.url), "utf8");
const providerSmoke = readFileSync(
  new URL("../lib/provider-smoke.py", import.meta.url),
  "utf8"
);
const secretGenerator = readFileSync(
  new URL("../lib/generate-secrets.py", import.meta.url),
  "utf8"
);
const secretLibraryDirectory = new URL("../lib/", import.meta.url);
const seaweedConfigRenderer = readFileSync(
  new URL("../../../infra/v2-029-upload-evidence/seaweed/render-seaweed-config.sh", import.meta.url),
  "utf8"
);
const productionAndroid = readFileSync(
  new URL("../../../.github/workflows/production-android.yml", import.meta.url),
  "utf8"
);
const productionImages = readFileSync(
  new URL("../../../.github/workflows/production-images.yml", import.meta.url),
  "utf8"
);

test("deploy requires digest-pinned production images and never builds on the VM", () => {
  assert.match(zapna, /ZAPNA_CORE_IMAGE.*@sha256/);
  assert.match(zapna, /ZAPNA_OPERATOR_IMAGE.*@sha256/);
  assert.match(zapna, /ZAPNA_SEAWEED_IMAGE.*@sha256/);
  assert.match(zapna, /compose up -d --wait --no-build/);
  assert.doesNotMatch(zapna, /docker (?:compose )?build/);
});

test("a bare Ubuntu host receives Docker and the Google Cloud CLI", () => {
  assert.match(zapna, /apt-get install -y -qq google-cloud-cli/);
  assert.match(zapna, /packages\.cloud\.google\.com\/apt cloud-sdk main/);
  assert.match(zapna, /docker-ce docker-ce-cli containerd\.io/);
});

test("private GHCR pulls authenticate from a root-only Secret Manager credential", () => {
  assert.match(zapna, /ZAPNA_GHCR_SECRET_NAME/);
  assert.match(zapna, /docker login ghcr\.io/);
  assert.match(zapna, /--password-stdin/);
  assert.match(zapna, /ghcr_read_token/);
});

test("GCP Artifact Registry pulls use the VM service account without a stored registry token", () => {
  assert.match(zapna, /ZAPNA_REGISTRY_AUTH_MODE/);
  assert.match(zapna, /gcloud auth print-access-token/);
  assert.match(zapna, /--username oauth2accesstoken/);
  assert.match(zapna, /docker login "\$ZAPNA_REGISTRY_HOST"/);
  assert.match(zapna, /case "\$ZAPNA_REGISTRY_AUTH_MODE" in/);
  assert.match(
    zapna,
    /mktemp -d "\$ZAPNA_PRIVATE_ROOT\/\.registry-auth\.XXXXXX"/
  );
  assert.match(zapna, /export DOCKER_CONFIG=\$ZAPNA_REGISTRY_DOCKER_CONFIG/);
  assert.match(zapna, /trap cleanup_registry_auth EXIT/);
  assert.match(zapna, /find "\$target".*-type f -delete/);
  assert.match(zapna, /trap - EXIT/);
  assert.match(provision, /artifactregistry\.googleapis\.com/);
  assert.match(provision, /roles\/artifactregistry\.reader/);
  assert.match(provisionWindows, /artifactregistry\.googleapis\.com/);
  assert.match(provisionWindows, /roles\/artifactregistry\.reader/);
});

test("production images publish to GHCR and Artifact Registry through GitHub OIDC", () => {
  assert.match(productionImages, /id-token: write/);
  assert.match(
    productionImages,
    /google-github-actions\/auth@7c6bc770dae815cd3e89ee6cdf493a5fab2cc093/
  );
  assert.match(productionImages, /workload_identity_provider:/);
  assert.match(productionImages, /token_format: access_token/);
  assert.match(productionImages, /username: oauth2accesstoken/);
  assert.match(productionImages, /GCP_ARTIFACT_REGISTRY_REPOSITORY/);
  assert.match(productionImages, /gcp_image:\$gcp_image/);
  assert.doesNotMatch(productionImages, /GCP_SERVICE_ACCOUNT_KEY/);
});

test("deploy preserves the stack and exposes no teardown or prune command", () => {
  assert.doesNotMatch(zapna, /\b(?:down|prune|system prune|volume rm)\b/);
  assert.match(zapna, /start_application_stack/);
  assert.match(zapna, /compose run --rm --no-deps database-baseline/);
  assert.match(zapna, /compose run --rm --no-deps database-authority/);
  assert.match(zapna, /compose run --rm --no-deps database-migrate/);
  assert.match(zapna, /compose run --rm --no-deps kratos-migrate/);
  assert.match(zapna, /compose stop core/);
  assert.match(
    zapna,
    /compose up -d --wait --no-build --no-deps core/
  );
  assert.match(
    zapna,
    /compose up -d --wait --no-build --no-deps variant-cache/
  );
  assert.match(
    zapna,
    /compose up -d --wait --no-build --no-deps public-edge/
  );
  assert.match(zapna, /zapna\.database-baseline\.v1/);
  assert.match(zapna, /write_runtime_identity/);
});

test("status requires the complete healthy service set and keeps readiness private", () => {
  assert.match(
    zapna,
    /map\(\.Service\) \| unique \| sort[\s\S]*"public-edge"[\s\S]*all\(\.\[\]; \.State == "running" and \.Health == "healthy"\)/,
  );
  assert.match(zapna, /https:\/\/api\.zapna\.shop\/health/);
  assert.doesNotMatch(
    zapna,
    /https:\/\/api\.zapna\.shop\/readiness/,
    "the internal-only readiness route must not be probed through the public listener",
  );
});

test("GCP production uses a dedicated network, IAP SSH, and public web only", () => {
  assert.match(provision, /--source-ranges 35\.235\.240\.0\/20/);
  assert.match(provision, /--rules tcp:80,tcp:443/);
  assert.match(provision, /--boot-disk-size 300GB/);
  assert.match(provision, /--boot-disk-type pd-standard/);
  assert.match(provision, /--machine-type n2-standard-4/);
  assert.doesNotMatch(provision, /tcp:(?:5432|4434|8200|8333|3310|2375)/);
  assert.match(provisionWindows, /35\.235\.240\.0\/20/);
  assert.match(provisionWindows, /--boot-disk-size 300GB/);
  assert.match(provisionWindows, /--boot-disk-type pd-standard/);
  assert.doesNotMatch(provisionWindows, /tcp:(?:5432|4434|8200|8333|3310|2375)/);
});

test("KMS metadata and container secret permissions are narrowly provisioned", () => {
  assert.match(provision, /--role roles\/cloudkms\.viewer/);
  assert.match(provisionWindows, /--role roles\/cloudkms\.viewer/);
  assert.match(zapna, /prepare_container_secret_permissions/);
  assert.match(zapna, /\[ ! -e "\$ZAPNA_SECRET_ROOT\/\$name" \] \|\| chmod 0444/);
  assert.doesNotMatch(
    zapna.match(/prepare_container_secret_permissions\(\) \{[\s\S]*?\n\}/)?.[0] ?? "",
    /internal_ca_key|ghcr_read_token|backup_encryption_key/
  );
  assert.match(zapna, /chmod 0444 "\$ZAPNA_SECRET_ROOT\/openbao_transit_token"/);
  assert.match(
    zapna,
    /compose exec -T openbao \/bin\/sh \/openbao\/config\/operator-command\.sh create-provisioner/
  );
  assert.doesNotMatch(
    zapna,
    /compose exec -T openbao \/openbao\/config\/operator-command\.sh/
  );
});

test("storage credentials satisfy the Seaweed contract and replace invalid legacy files", () => {
  assert.match(secretGenerator, /ensure_storage_credentials/);
  assert.match(
    seaweedConfigRenderer,
    /\*\[!A-Za-z0-9_-\]\*\) exit 78/
  );
  const root = mkdtempSync(join(tmpdir(), "zapna-storage-credentials-"));
  const credentials = join(root, "upload_s3_credentials");
  writeFileSync(
    credentials,
    `[default]\naws_access_key_id=${"A".repeat(20)}\naws_secret_access_key=${"a".repeat(63)}.\n`
  );
  try {
    const python = process.platform === "win32" ? "python" : "python3";
    const result = spawnSync(
      python,
      [
        "-c",
        "from pathlib import Path; import sys; from storage_credentials import ensure_storage_credentials; ensure_storage_credentials(Path(sys.argv[1]))",
        credentials,
      ],
      {
        cwd: secretLibraryDirectory,
        encoding: "utf8",
      }
    );
    assert.equal(result.status, 0, result.stderr);
    const repaired = readFileSync(credentials, "utf8");
    assert.match(
      repaired,
      /^\[default\]\naws_access_key_id=[A-Z0-9]{20,64}\naws_secret_access_key=[A-Za-z0-9_-]{32,128}\n$/
    );
    const repeated = spawnSync(
      python,
      [
        "-c",
        "from pathlib import Path; import sys; from storage_credentials import ensure_storage_credentials; ensure_storage_credentials(Path(sys.argv[1]))",
        credentials,
      ],
      {
        cwd: secretLibraryDirectory,
        encoding: "utf8",
      }
    );
    assert.equal(repeated.status, 0, repeated.stderr);
    assert.equal(readFileSync(credentials, "utf8"), repaired);
    chmodSync(credentials, 0o600);
    const rendererValid =
      `aws_secret_access_key=${"s".repeat(32)}\n\n` +
      `[default]\naws_access_key_id=${"B".repeat(20)}`;
    writeFileSync(credentials, rendererValid);
    const preserved = spawnSync(
      python,
      [
        "-c",
        "from pathlib import Path; import sys; from storage_credentials import ensure_storage_credentials; ensure_storage_credentials(Path(sys.argv[1]))",
        credentials,
      ],
      {
        cwd: secretLibraryDirectory,
        encoding: "utf8",
      }
    );
    assert.equal(preserved.status, 0, preserved.stderr);
    assert.equal(readFileSync(credentials, "utf8"), rendererValid);
    if (process.platform !== "win32") {
      rmSync(credentials);
      symlinkSync(join(root, "missing-credential"), credentials);
      const rejected = spawnSync(
        python,
        [
          "-c",
          "from pathlib import Path; import sys; from storage_credentials import ensure_storage_credentials; ensure_storage_credentials(Path(sys.argv[1]))",
          credentials,
        ],
        {
          cwd: secretLibraryDirectory,
          encoding: "utf8",
        }
      );
      assert.notEqual(rejected.status, 0);
    }
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
});

test("Core private TLS uses one exact SAN and repairs the deployed legacy pair once", () => {
  const root = mkdtempSync(join(tmpdir(), "zapna-core-private-tls-"));
  const python = process.platform === "win32" ? "python" : "python3";
  const program = `
from pathlib import Path
import datetime
import importlib.util
import sys
from cryptography import x509
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import rsa
from cryptography.x509.oid import NameOID

spec = importlib.util.spec_from_file_location(
    "generate_secrets", Path.cwd() / "generate-secrets.py"
)
generator = importlib.util.module_from_spec(spec)
spec.loader.exec_module(generator)
generator.hashes = hashes

root = Path(sys.argv[1])
root.mkdir(parents=True, exist_ok=True, mode=0o700)
ca_key, ca_cert = generator.ensure_ca(root)

def write_legacy_core_pair(dns_names):
    now = datetime.datetime.now(datetime.timezone.utc)
    key = rsa.generate_private_key(public_exponent=65537, key_size=2048)
    certificate = (
        x509.CertificateBuilder()
        .subject_name(
            x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, dns_names[0])])
        )
        .issuer_name(ca_cert.subject)
        .public_key(key.public_key())
        .serial_number(x509.random_serial_number())
        .not_valid_before(now - datetime.timedelta(minutes=5))
        .not_valid_after(now + datetime.timedelta(days=825))
        .add_extension(
            x509.SubjectAlternativeName([x509.DNSName(value) for value in dns_names]),
            critical=False,
        )
        .add_extension(
            x509.BasicConstraints(ca=False, path_length=None),
            critical=True,
        )
        .add_extension(
            x509.ExtendedKeyUsage([x509.ExtendedKeyUsageOID.SERVER_AUTH]),
            critical=False,
        )
        .sign(ca_key, hashes.SHA256())
    )
    generator.overwrite_public(
        root / "core_internal_tls_key.pem",
        key.private_bytes(
            serialization.Encoding.PEM,
            serialization.PrivateFormat.PKCS8,
            serialization.NoEncryption(),
        ),
        0o400,
    )
    generator.overwrite_public(
        root / "core_internal_tls_cert.pem",
        certificate.public_bytes(serialization.Encoding.PEM),
        0o444,
    )

write_legacy_core_pair(["core", "zapna-variant-origin.internal"])
legacy_certificate = (root / "core_internal_tls_cert.pem").read_bytes()
legacy_key = (root / "core_internal_tls_key.pem").read_bytes()

original_overwrite_public = generator.overwrite_public
interrupted = False
def interrupt_after_key(path, data, mode):
    global interrupted
    original_overwrite_public(path, data, mode)
    if path.name == "core_internal_tls_key.pem" and not interrupted:
        interrupted = True
        raise RuntimeError("injected interruption after Core TLS key replacement")

generator.overwrite_public = interrupt_after_key
try:
    generator.ensure_inventory(root, "a" * 40)
    raise AssertionError("Core TLS rotation unexpectedly survived fault injection")
except RuntimeError as error:
    assert "injected interruption" in str(error), error
finally:
    generator.overwrite_public = original_overwrite_public

assert (root / "core_internal_tls_cert.pem").read_bytes() == legacy_certificate
assert (root / "core_internal_tls_key.pem").read_bytes() != legacy_key
generator.ensure_inventory(root, "a" * 40)
certificate_path = root / "core_internal_tls_cert.pem"
key_path = root / "core_internal_tls_key.pem"
certificate = x509.load_pem_x509_certificate(certificate_path.read_bytes())
key = serialization.load_pem_private_key(key_path.read_bytes(), password=None)
dns_names = certificate.extensions.get_extension_for_class(
    x509.SubjectAlternativeName
).value.get_values_for_type(x509.DNSName)
assert dns_names == ["zapna-variant-origin.internal"], dns_names
assert certificate_path.read_bytes() != legacy_certificate
assert key_path.read_bytes() != legacy_key
assert certificate.public_key().public_numbers() == key.public_key().public_numbers()
key_usage = certificate.extensions.get_extension_for_class(x509.KeyUsage).value
assert key_usage.digital_signature

write_legacy_core_pair(["zapna-variant-origin.internal"])
missing_key_usage_certificate = certificate_path.read_bytes()
generator.ensure_inventory(root, "b" * 40)
certificate = x509.load_pem_x509_certificate(certificate_path.read_bytes())
assert certificate_path.read_bytes() != missing_key_usage_certificate
assert certificate.extensions.get_extension_for_class(
    x509.KeyUsage
).value.digital_signature

reconciled_certificate = certificate_path.read_bytes()
reconciled_key = key_path.read_bytes()
generator.ensure_inventory(root, "c" * 40)
assert certificate_path.read_bytes() == reconciled_certificate
assert key_path.read_bytes() == reconciled_key
`;
  try {
    const result = spawnSync(python, ["-c", program, root], {
      cwd: secretLibraryDirectory,
      encoding: "utf8",
    });
    assert.equal(result.status, 0, result.stderr);
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
});

test("persisted internal CA authority is validated before inventory mutation", () => {
  const root = mkdtempSync(join(tmpdir(), "zapna-invalid-private-ca-"));
  const python = process.platform === "win32" ? "python" : "python3";
  const program = `
from pathlib import Path
import importlib.util
import sys
from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric import rsa

spec = importlib.util.spec_from_file_location(
    "generate_secrets", Path.cwd() / "generate-secrets.py"
)
generator = importlib.util.module_from_spec(spec)
spec.loader.exec_module(generator)

root = Path(sys.argv[1])
root.mkdir(parents=True, exist_ok=True, mode=0o700)
generator.ensure_ca(root)

wrong_ca_key = rsa.generate_private_key(public_exponent=65537, key_size=3072)
generator.overwrite_public(
    root / "internal_ca_key.pem",
    wrong_ca_key.private_bytes(
        serialization.Encoding.PEM,
        serialization.PrivateFormat.PKCS8,
        serialization.NoEncryption(),
    ),
    0o400,
)
inventory_before = sorted(path.name for path in root.iterdir())
try:
    generator.ensure_inventory(root, "b" * 40)
    raise AssertionError("mismatched internal CA authority was accepted")
except RuntimeError as error:
    assert "internal CA credential contract mismatch" in str(error), error

assert sorted(path.name for path in root.iterdir()) == inventory_before
`;
  try {
    const result = spawnSync(python, ["-c", program, root], {
      cwd: secretLibraryDirectory,
      encoding: "utf8",
    });
    assert.equal(result.status, 0, result.stderr);
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
});

test("parser downstream service tokens are generated privately and only hashes reach Core", () => {
  for (const name of [
    "import_parser_mapping_sample_token",
    "import_parser_publish_handoff_token",
  ]) {
    assert.match(secretGenerator, new RegExp(`"${name}": 48`));
    assert.match(zapna, new RegExp(`ZAPNA_SECRET_ROOT/${name}`));
  }
  assert.match(
    zapna,
    /ZAPNA_IMPORT_PARSER_MAPPING_SAMPLE_TOKEN_SHA256=%s/
  );
  assert.match(
    zapna,
    /ZAPNA_IMPORT_PARSER_PUBLISH_HANDOFF_TOKEN_SHA256=%s/
  );
  assert.doesNotMatch(
    zapna,
    /printf 'ZAPNA_IMPORT_PARSER_(?:MAPPING_SAMPLE|PUBLISH_HANDOFF)_TOKEN=%s/
  );
});

test("backup is encrypted before upload and restore is isolated", () => {
  assert.match(backup, /openssl enc -aes-256-cbc -pbkdf2/);
  assert.match(backup, /gcloud storage cp\s+\\?\s*"\$encrypted"/);
  assert.match(backup, /gcloud kms encrypt/);
  assert.match(backup, /gcloud kms decrypt/);
  assert.match(zapna, /zapna-backup\.timer/);
  assert.match(
    zapna,
    /bash "\$ZAPNA_RELEASE_ROOT\/tools\/zapna-deploy\/lib\/backup\.sh" create/,
  );
  assert.match(
    zapna,
    /bash "\$ZAPNA_RELEASE_ROOT\/tools\/zapna-deploy\/lib\/backup\.sh" restore/,
  );
  assert.match(backup, /pg_restore[\s\S]*--no-owner --no-privileges/);
  assert.match(backup, /cleanup_restore_resources/);
  assert.match(backup, /nonce=\$\(openssl rand -hex 8\)/);
  const restoreBody = backup.slice(backup.indexOf("validate_restore()"));
  const cleanupArmedAt = restoreBody.indexOf("trap cleanup_restore_resources EXIT");
  assert.ok(cleanupArmedAt >= 0);
  for (const failurePoint of [
    'gcloud storage cp "$source"',
    "openssl enc -d",
    'docker volume create "$volume"',
  ]) {
    assert.ok(
      cleanupArmedAt < restoreBody.indexOf(failurePoint),
      `cleanup must be armed before ${failurePoint}`,
    );
  }
  assert.ok(
    restoreBody.indexOf('docker volume create "$volume"') <
      restoreBody.indexOf("RESTORE_VOLUME=$volume"),
  );
  assert.ok(
    restoreBody.indexOf('docker run -d --name "$container"') <
      restoreBody.indexOf("RESTORE_CONTAINER=$container"),
  );
  for (const role of [
    "zapna_core_migrator",
    "zapna_core_owner",
    "zapna_core_runtime",
    "zapna_import_parser_maintenance",
    "zapna_import_parser_raw_executor",
  ]) {
    assert.match(restoreBody, new RegExp(`\\b${role}\\b`));
  }
  assert.match(
    restoreBody,
    /CREATE ROLE[\s\S]*NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOBYPASSRLS/,
  );
  assert.match(backup, /zapna-restore-validation-/);
  assert.doesNotMatch(backup, /docker compose down/);
});

test("rollback activates an immutable prior release instead of redeploying current", () => {
  assert.match(zapna, /previous-release/);
  assert.match(zapna, /prepare_release_transition/);
  assert.match(zapna, /rollback\(\)/);
  assert.match(zapna, /ZAPNA_CONFIG=\$config/);
});

test("deploy installs the operator CLI from the selected immutable release", () => {
  assert.match(
    zapna,
    /install -m 0755 "\$ZAPNA_RELEASE_ROOT\/tools\/zapna-deploy\/bin\/zapna" \/usr\/local\/bin\/zapna/,
  );
});

test("provider smoke is non-delivering and emits only fixed safe status", () => {
  assert.match(zapna, /provider-smoke\.py/);
  assert.match(providerSmoke, /report\/logs\/p\/widget/);
  assert.match(providerSmoke, /maps\.googleapis\.com\/maps\/api\/geocode\/json/);
  assert.doesNotMatch(providerSmoke, /sendOtp|\/otp\/send|phone_e164/);
  assert.match(providerSmoke, /zapna\.provider-smoke\.v1/);
});

test("owner invitation is interactive and secrets stay outside arguments", () => {
  assert.match(zapna, /\[ -t 0 \]/);
  assert.match(zapna, /\/run\/zapna-owner-phone/);
  assert.doesNotMatch(zapna, /--owner-phone/);
});

test("production APKs build independently with bounded Gradle memory", () => {
  for (const app of ["customer-app", "picker-app", "rider-app"]) {
    assert.match(productionAndroid, new RegExp(`app: ${app}`));
  }
  assert.match(productionAndroid, /fail-fast: false/);
  assert.match(productionAndroid, /MaxMetaspaceSize=1536m/);
  assert.match(productionAndroid, /--max-workers=2/);
  assert.match(productionAndroid, /certificate_cn: Zapna Customer Release/);
  assert.match(productionAndroid, /certificate_cn: Zapna Picker Release/);
  assert.match(productionAndroid, /certificate_cn: Zapna Rider Release/);
  assert.match(productionAndroid, /certificate_sha256: F9:71:29:34/);
  assert.match(productionAndroid, /certificate_sha256: F4:65:86:1C/);
  assert.match(productionAndroid, /certificate_sha256: 7A:BC:B1:67/);
  assert.match(productionAndroid, /keytool[\s\S]*-storepass:env/);
  assert.match(productionAndroid, /:app:signingReport/);
  assert.match(productionAndroid, /Config: release/);
  assert.match(productionAndroid, /Alias: \$\{\!alias_var\}/);
  assert.match(productionAndroid, /SHA-256: \$ZAPNA_BUILD_CERTIFICATE_SHA256/);
  assert.match(productionAndroid, /apksigner.*verify/s);
  assert.match(productionAndroid, /APK Signature Scheme v2\): true/);
  assert.match(productionAndroid, /CN=\$ZAPNA_BUILD_CERTIFICATE_CN/);
  assert.match(productionAndroid, /expected_certificate_digest/);
  assert.match(productionAndroid, /ZAPNA_BUILD_CERTIFICATE_SHA256/);
  assert.match(productionAndroid, /! grep -Fq "CN=Android Debug"/);
  assert.match(productionAndroid, /zapna-production-\$\{\{ matrix\.output \}\}-\$\{\{ github\.sha \}\}/);
  assert.doesNotMatch(
    productionAndroid,
    /build_app customer-app[\s\S]*build_app picker-app[\s\S]*build_app rider-app/
  );
});
