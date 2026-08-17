#!/usr/bin/env python3
"""Generate the Zapna host-owned secret inventory without printing secret data."""

from __future__ import annotations

import argparse
import base64
import datetime
import hashlib
import ipaddress
import json
import os
import secrets
import stat
import string
import tempfile
from pathlib import Path

from cryptography import x509
from cryptography.exceptions import InvalidSignature
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import ed25519, padding, rsa
from cryptography.x509.oid import NameOID

from storage_credentials import ensure_storage_credentials


SAFE_ALPHABET = string.ascii_letters + string.digits + "._-"


def atomic_write(path: Path, data: bytes, mode: int) -> None:
    if path.exists():
        return
    path.parent.mkdir(parents=True, exist_ok=True, mode=0o700)
    fd, temporary = tempfile.mkstemp(prefix=f".{path.name}.", dir=path.parent)
    try:
        os.fchmod(fd, mode)
        with os.fdopen(fd, "wb") as handle:
            handle.write(data)
            handle.flush()
            os.fsync(handle.fileno())
        os.replace(temporary, path)
        os.chmod(path, mode)
    finally:
        if os.path.exists(temporary):
            os.unlink(temporary)


def overwrite_public(path: Path, data: bytes, mode: int) -> None:
    path.parent.mkdir(parents=True, exist_ok=True, mode=0o700)
    fd, temporary = tempfile.mkstemp(prefix=f".{path.name}.", dir=path.parent)
    try:
        temporary_mode = mode | stat.S_IWUSR if os.name == "nt" else mode
        os.fchmod(fd, temporary_mode)
        with os.fdopen(fd, "wb") as handle:
            handle.write(data)
            handle.flush()
            os.fsync(handle.fileno())
        if os.name == "nt" and path.exists():
            os.chmod(path, path.stat().st_mode | stat.S_IWUSR)
        os.replace(temporary, path)
        os.chmod(path, mode)
    finally:
        if os.path.exists(temporary):
            if os.name == "nt":
                os.chmod(temporary, stat.S_IWUSR)
            os.unlink(temporary)


def random_text(length: int) -> str:
    return "".join(secrets.choice(SAFE_ALPHABET) for _ in range(length))


def b64url(value: bytes) -> str:
    return base64.urlsafe_b64encode(value).rstrip(b"=").decode("ascii")


def ensure_ca(root: Path) -> tuple[rsa.RSAPrivateKey, x509.Certificate]:
    key_path = root / "internal_ca_key.pem"
    cert_path = root / "internal_ca_cert.pem"
    if key_path.exists() and cert_path.exists():
        key = serialization.load_pem_private_key(key_path.read_bytes(), password=None)
        cert = x509.load_pem_x509_certificate(cert_path.read_bytes())
        if not isinstance(key, rsa.RSAPrivateKey):
            raise RuntimeError("internal CA key has the wrong type")
        return key, cert

    now = datetime.datetime.now(datetime.timezone.utc)
    key = rsa.generate_private_key(public_exponent=65537, key_size=3072)
    subject = x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, "Zapna Production Internal CA")])
    cert = (
        x509.CertificateBuilder()
        .subject_name(subject)
        .issuer_name(subject)
        .public_key(key.public_key())
        .serial_number(x509.random_serial_number())
        .not_valid_before(now - datetime.timedelta(minutes=5))
        .not_valid_after(now + datetime.timedelta(days=3650))
        .add_extension(x509.BasicConstraints(ca=True, path_length=0), critical=True)
        .add_extension(
            x509.KeyUsage(
                digital_signature=True,
                key_encipherment=False,
                content_commitment=False,
                data_encipherment=False,
                key_agreement=False,
                key_cert_sign=True,
                crl_sign=True,
                encipher_only=False,
                decipher_only=False,
            ),
            critical=True,
        )
        .sign(key, hashes.SHA256())
    )
    atomic_write(
        key_path,
        key.private_bytes(
            serialization.Encoding.PEM,
            serialization.PrivateFormat.PKCS8,
            serialization.NoEncryption(),
        ),
        0o400,
    )
    atomic_write(cert_path, cert.public_bytes(serialization.Encoding.PEM), 0o444)
    return key, cert


def ensure_certificate(
    root: Path,
    name: str,
    dns_names: list[str],
    ca_key: rsa.RSAPrivateKey,
    ca_cert: x509.Certificate,
    client: bool = False,
    legacy_dns_names: tuple[tuple[str, ...], ...] = (),
) -> None:
    key_path = root / f"{name}_tls_key.pem"
    cert_path = root / f"{name}_tls_cert.pem"
    if key_path.is_symlink() or cert_path.is_symlink():
        raise RuntimeError(f"{name} TLS credentials must not be symlinks")
    key_exists = key_path.exists()
    cert_exists = cert_path.exists()
    if key_exists != cert_exists:
        raise RuntimeError(f"{name} TLS credential pair is incomplete")
    replace_existing = False
    if key_exists:
        if certificate_matches_contract(
            key_path, cert_path, dns_names, ca_cert, client
        ):
            return
        if not any(
            certificate_matches_contract(
                key_path, cert_path, list(legacy_names), ca_cert, client
            )
            for legacy_names in legacy_dns_names
        ):
            raise RuntimeError(f"{name} TLS credential contract mismatch")
        replace_existing = True

    now = datetime.datetime.now(datetime.timezone.utc)
    key = rsa.generate_private_key(public_exponent=65537, key_size=2048)
    subject = x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, dns_names[0])])
    usages = [x509.ExtendedKeyUsageOID.CLIENT_AUTH] if client else [x509.ExtendedKeyUsageOID.SERVER_AUTH]
    san = [x509.DNSName(value) for value in dns_names]
    if "127.0.0.1" in dns_names:
        san = [
            x509.IPAddress(ipaddress.ip_address(value)) if value == "127.0.0.1" else x509.DNSName(value)
            for value in dns_names
        ]
    cert = (
        x509.CertificateBuilder()
        .subject_name(subject)
        .issuer_name(ca_cert.subject)
        .public_key(key.public_key())
        .serial_number(x509.random_serial_number())
        .not_valid_before(now - datetime.timedelta(minutes=5))
        .not_valid_after(now + datetime.timedelta(days=825))
        .add_extension(x509.SubjectAlternativeName(san), critical=False)
        .add_extension(x509.BasicConstraints(ca=False, path_length=None), critical=True)
        .add_extension(x509.ExtendedKeyUsage(usages), critical=False)
        .sign(ca_key, hashes.SHA256())
    )
    key_bytes = key.private_bytes(
        serialization.Encoding.PEM,
        serialization.PrivateFormat.PKCS8,
        serialization.NoEncryption(),
    )
    cert_bytes = cert.public_bytes(serialization.Encoding.PEM)
    if replace_existing:
        overwrite_public(key_path, key_bytes, 0o400)
        overwrite_public(cert_path, cert_bytes, 0o444)
        return
    atomic_write(key_path, key_bytes, 0o400)
    atomic_write(cert_path, cert_bytes, 0o444)


def certificate_matches_contract(
    key_path: Path,
    cert_path: Path,
    dns_names: list[str],
    ca_cert: x509.Certificate,
    client: bool,
) -> bool:
    try:
        key = serialization.load_pem_private_key(
            key_path.read_bytes(), password=None
        )
        certificate = x509.load_pem_x509_certificate(cert_path.read_bytes())
        if not isinstance(key, rsa.RSAPrivateKey) or key.key_size < 2048:
            return False
        key_public = key.public_key().public_bytes(
            serialization.Encoding.DER,
            serialization.PublicFormat.SubjectPublicKeyInfo,
        )
        certificate_public = certificate.public_key().public_bytes(
            serialization.Encoding.DER,
            serialization.PublicFormat.SubjectPublicKeyInfo,
        )
        if key_public != certificate_public or certificate.issuer != ca_cert.subject:
            return False
        ca_public_key = ca_cert.public_key()
        if not isinstance(ca_public_key, rsa.RSAPublicKey):
            return False
        ca_public_key.verify(
            certificate.signature,
            certificate.tbs_certificate_bytes,
            padding.PKCS1v15(),
            certificate.signature_hash_algorithm,
        )
        expected_subject = x509.Name(
            [x509.NameAttribute(NameOID.COMMON_NAME, dns_names[0])]
        )
        if certificate.subject != expected_subject:
            return False
        alternative_names = certificate.extensions.get_extension_for_class(
            x509.SubjectAlternativeName
        ).value
        expected_dns = [value for value in dns_names if value != "127.0.0.1"]
        expected_ips = [
            ipaddress.ip_address(value)
            for value in dns_names
            if value == "127.0.0.1"
        ]
        if (
            alternative_names.get_values_for_type(x509.DNSName) != expected_dns
            or alternative_names.get_values_for_type(x509.IPAddress) != expected_ips
        ):
            return False
        constraints = certificate.extensions.get_extension_for_class(
            x509.BasicConstraints
        ).value
        if constraints.ca:
            return False
        usages = certificate.extensions.get_extension_for_class(
            x509.ExtendedKeyUsage
        ).value
        expected_usage = (
            x509.ExtendedKeyUsageOID.CLIENT_AUTH
            if client
            else x509.ExtendedKeyUsageOID.SERVER_AUTH
        )
        if list(usages) != [expected_usage]:
            return False
        now = datetime.datetime.now(datetime.timezone.utc)
        not_before = getattr(certificate, "not_valid_before_utc", None)
        if not_before is None:
            not_before = certificate.not_valid_before.replace(
                tzinfo=datetime.timezone.utc
            )
        not_after = getattr(certificate, "not_valid_after_utc", None)
        if not_after is None:
            not_after = certificate.not_valid_after.replace(
                tzinfo=datetime.timezone.utc
            )
        return not_before <= now < not_after
    except (
        InvalidSignature,
        OSError,
        TypeError,
        ValueError,
        x509.ExtensionNotFound,
    ):
        return False


def ensure_step_up_keys(root: Path) -> None:
    private_path = root / "core_step_up_signing_key.json"
    public_path = root / "core_step_up_jwks_public_keys.json"
    if private_path.exists() and public_path.exists():
        return
    key = ed25519.Ed25519PrivateKey.generate()
    private_raw = key.private_bytes(
        serialization.Encoding.Raw,
        serialization.PrivateFormat.Raw,
        serialization.NoEncryption(),
    )
    public_raw = key.public_key().public_bytes(
        serialization.Encoding.Raw,
        serialization.PublicFormat.Raw,
    )
    kid = f"production-{secrets.token_hex(8)}"
    publish_at = (
        datetime.datetime.now(datetime.timezone.utc) - datetime.timedelta(minutes=5)
    ).replace(microsecond=0).isoformat().replace("+00:00", "Z")
    public = {"kid": kid, "x": b64url(public_raw), "publish_at": publish_at}
    atomic_write(public_path, (json.dumps([public], separators=(",", ":")) + "\n").encode(), 0o400)
    atomic_write(
        private_path,
        (json.dumps({**public, "d": b64url(private_raw)}, separators=(",", ":")) + "\n").encode(),
        0o400,
    )


def ensure_inventory(root: Path, candidate_sha: str) -> None:
    root.mkdir(parents=True, exist_ok=True, mode=0o700)
    os.chmod(root, 0o700)
    for name, length in {
        "postgres_password": 48,
        "postgres_app_password": 48,
        "kratos_database_password": 48,
        "postgres_migrator_password": 48,
        "migration_evidence_hash_salt": 48,
        "upload_variant_origin_token": 48,
        "kratos_cookie_secret": 48,
        "kratos_cipher_secret": 32,
        "core_catalog_read_cursor_secret": 48,
        "core_auth_reference_hmac_secret": 48,
        "core_kratos_admin_bearer_token": 48,
        "operator_import_mapping_cursor_secret": 48,
        "operator_import_mapping_token": 48,
        "import_parser_mapping_sample_token": 48,
        "import_parser_publish_handoff_token": 48,
    }.items():
        atomic_write(root / name, f"{random_text(length)}\n".encode(), 0o400)

    ensure_storage_credentials(root / "upload_s3_credentials")
    atomic_write(
        root / "upload_provider_environment",
        b"ZAPNA_TEST_S3_BUCKET=zapna-private-uploads\n"
        b"ZAPNA_TEST_S3_KMS_KEY_ID=zapna-v2-029-upload\n",
        0o400,
    )
    keyring = {
        "schema_version": "v2-029.storage-reference-keyring.v1",
        "synthetic": False,
        "primary": {
            "id": f"production-{secrets.token_hex(8)}",
            "key_base64": base64.b64encode(secrets.token_bytes(32)).decode(),
        },
        "decrypt_only": [],
    }
    atomic_write(
        root / "upload_storage_ref_keyring.json",
        (json.dumps(keyring, separators=(",", ":")) + "\n").encode(),
        0o400,
    )
    ensure_step_up_keys(root)

    ca_key, ca_cert = ensure_ca(root)
    certificates = {
        "seaweed": (["seaweed"], False),
        "storage_ingress": (["storage-ingress"], False),
        "openbao": (["openbao"], False),
        "core_internal": (["zapna-variant-origin.internal"], False),
        "nginx_public": (["variant-cache"], False),
        "nginx_origin_client": (["nginx-origin.internal"], True),
        "kratos": (["kratos"], False),
    }
    for name, (dns_names, client) in certificates.items():
        legacy_dns_names = (
            (("core", "zapna-variant-origin.internal"),)
            if name == "core_internal"
            else ()
        )
        ensure_certificate(
            root,
            name,
            dns_names,
            ca_key,
            ca_cert,
            client,
            legacy_dns_names,
        )

    overwrite_public(root / "candidate_sha", f"{candidate_sha}\n".encode(), 0o444)
    overwrite_public(
        root / "release_id",
        f"production-{candidate_sha[:16]}\n".encode(),
        0o444,
    )


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", required=True)
    parser.add_argument("--candidate-sha", required=True)
    options = parser.parse_args()
    if not os.path.isabs(options.root):
        raise SystemExit("secret root must be absolute")
    if len(options.candidate_sha) != 40 or any(ch not in string.hexdigits for ch in options.candidate_sha):
        raise SystemExit("candidate SHA must be 40 hexadecimal characters")
    root = Path(options.root)
    ensure_inventory(root, options.candidate_sha.lower())
    inventory_hash = hashlib.sha256(
        "\n".join(sorted(path.name for path in root.iterdir() if path.is_file())).encode()
    ).hexdigest()
    print(json.dumps({"schema_version": "zapna.production-secrets.v1", "inventory_sha256": inventory_hash}))


if __name__ == "__main__":
    main()
