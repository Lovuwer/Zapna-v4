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
    if key_path.is_symlink() or cert_path.is_symlink():
        raise RuntimeError("internal CA credentials must not be symlinks")
    key_exists = key_path.exists()
    cert_exists = cert_path.exists()
    if key_exists != cert_exists:
        raise RuntimeError("internal CA credential pair is incomplete")
    if key_exists:
        try:
            key = serialization.load_pem_private_key(
                key_path.read_bytes(), password=None
            )
            cert = x509.load_pem_x509_certificate(cert_path.read_bytes())
        except (OSError, TypeError, ValueError) as error:
            raise RuntimeError(
                "internal CA credential contract mismatch"
            ) from error
        if not internal_ca_matches_contract(key, cert):
            raise RuntimeError("internal CA credential contract mismatch")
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


def internal_ca_matches_contract(
    key: object,
    certificate: x509.Certificate,
) -> bool:
    try:
        if not isinstance(key, rsa.RSAPrivateKey) or key.key_size < 3072:
            return False
        key_public = key.public_key().public_bytes(
            serialization.Encoding.DER,
            serialization.PublicFormat.SubjectPublicKeyInfo,
        )
        certificate_public_key = certificate.public_key()
        if not isinstance(certificate_public_key, rsa.RSAPublicKey):
            return False
        certificate_public = certificate_public_key.public_bytes(
            serialization.Encoding.DER,
            serialization.PublicFormat.SubjectPublicKeyInfo,
        )
        expected_subject = x509.Name(
            [
                x509.NameAttribute(
                    NameOID.COMMON_NAME,
                    "Zapna Production Internal CA",
                )
            ]
        )
        if (
            key_public != certificate_public
            or certificate.subject != expected_subject
            or certificate.issuer != expected_subject
        ):
            return False
        certificate_public_key.verify(
            certificate.signature,
            certificate.tbs_certificate_bytes,
            padding.PKCS1v15(),
            certificate.signature_hash_algorithm,
        )
        constraints = certificate.extensions.get_extension_for_class(
            x509.BasicConstraints
        ).value
        key_usage = certificate.extensions.get_extension_for_class(
            x509.KeyUsage
        ).value
        return (
            constraints.ca
            and constraints.path_length == 0
            and key_usage.digital_signature
            and key_usage.key_cert_sign
            and key_usage.crl_sign
            and not key_usage.key_encipherment
            and not key_usage.content_commitment
            and not key_usage.data_encipherment
            and not key_usage.key_agreement
            and certificate_valid_now(certificate)
        )
    except (
        InvalidSignature,
        TypeError,
        ValueError,
        x509.ExtensionNotFound,
    ):
        return False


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
    rotation_path = root / f".{name}_tls_rotation.v1.json"
    if (
        key_path.is_symlink()
        or cert_path.is_symlink()
        or rotation_path.is_symlink()
    ):
        raise RuntimeError(f"{name} TLS credentials must not be symlinks")
    if rotation_path.exists():
        complete_certificate_rotation(
            name,
            key_path,
            cert_path,
            rotation_path,
            dns_names,
            legacy_dns_names,
            ca_cert,
            client,
        )
        return

    key_exists = key_path.exists()
    cert_exists = cert_path.exists()
    if key_exists != cert_exists:
        raise RuntimeError(f"{name} TLS credential pair is incomplete")
    if key_exists:
        if certificate_matches_contract(
            key_path, cert_path, dns_names, ca_cert, client
        ):
            return
        if not any(
            certificate_matches_contract(
                key_path,
                cert_path,
                list(legacy_names),
                ca_cert,
                client,
                allow_missing_key_usage=True,
            )
            for legacy_names in legacy_dns_names
        ):
            raise RuntimeError(f"{name} TLS credential contract mismatch")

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
        .add_extension(
            x509.KeyUsage(
                digital_signature=True,
                key_encipherment=False,
                content_commitment=False,
                data_encipherment=False,
                key_agreement=False,
                key_cert_sign=False,
                crl_sign=False,
                encipher_only=False,
                decipher_only=False,
            ),
            critical=True,
        )
        .add_extension(x509.ExtendedKeyUsage(usages), critical=False)
        .sign(ca_key, hashes.SHA256())
    )
    key_bytes = key.private_bytes(
        serialization.Encoding.PEM,
        serialization.PrivateFormat.PKCS8,
        serialization.NoEncryption(),
    )
    cert_bytes = cert.public_bytes(serialization.Encoding.PEM)
    rotation = {
        "schema_version": "zapna.tls-pair-rotation.v1",
        "key_pem_b64": base64.b64encode(key_bytes).decode("ascii"),
        "certificate_pem_b64": base64.b64encode(cert_bytes).decode("ascii"),
    }
    atomic_write(
        rotation_path,
        (json.dumps(rotation, sort_keys=True, separators=(",", ":")) + "\n").encode(
            "utf-8"
        ),
        0o400,
    )
    complete_certificate_rotation(
        name,
        key_path,
        cert_path,
        rotation_path,
        dns_names,
        legacy_dns_names,
        ca_cert,
        client,
    )


def complete_certificate_rotation(
    name: str,
    key_path: Path,
    cert_path: Path,
    rotation_path: Path,
    dns_names: list[str],
    legacy_dns_names: tuple[tuple[str, ...], ...],
    ca_cert: x509.Certificate,
    client: bool,
) -> None:
    key_bytes, cert_bytes = read_certificate_rotation(rotation_path)
    if not certificate_pair_bytes_match_contract(
        key_bytes,
        cert_bytes,
        dns_names,
        ca_cert,
        client,
    ):
        raise RuntimeError(f"{name} TLS rotation authority is invalid")

    staged_key_public = private_key_public_bytes(key_bytes)
    staged_certificate_public = certificate_public_bytes(cert_bytes)
    if (
        staged_key_public is None
        or staged_certificate_public is None
        or staged_key_public != staged_certificate_public
    ):
        raise RuntimeError(f"{name} TLS rotation authority is invalid")

    key_exists = key_path.exists()
    cert_exists = cert_path.exists()
    if key_path.is_symlink() or cert_path.is_symlink():
        raise RuntimeError(f"{name} TLS credentials must not be symlinks")
    if key_exists and cert_exists and certificate_matches_contract(
        key_path,
        cert_path,
        dns_names,
        ca_cert,
        client,
    ):
        remove_private_file(rotation_path)
        return

    current_key_public = (
        private_key_public_bytes(key_path.read_bytes()) if key_exists else None
    )
    current_certificate_public = (
        certificate_public_bytes(cert_path.read_bytes()) if cert_exists else None
    )
    if key_exists and current_key_public is None:
        raise RuntimeError(f"{name} TLS interrupted rotation key is invalid")
    if cert_exists and current_certificate_public is None:
        raise RuntimeError(
            f"{name} TLS interrupted rotation certificate is invalid"
        )
    if cert_exists and not (
        certificate_bytes_match_issued_contract(
            cert_path.read_bytes(),
            dns_names,
            ca_cert,
            client,
        )
        or any(
            certificate_bytes_match_issued_contract(
                cert_path.read_bytes(),
                list(legacy_names),
                ca_cert,
                client,
                allow_missing_key_usage=True,
            )
            for legacy_names in legacy_dns_names
        )
    ):
        raise RuntimeError(
            f"{name} TLS interrupted rotation certificate contract mismatch"
        )
    if key_exists and current_key_public not in {
        staged_key_public,
        current_certificate_public,
    }:
        raise RuntimeError(
            f"{name} TLS interrupted rotation key contract mismatch"
        )

    overwrite_public(key_path, key_bytes, 0o400)
    overwrite_public(cert_path, cert_bytes, 0o444)
    if not certificate_matches_contract(
        key_path,
        cert_path,
        dns_names,
        ca_cert,
        client,
    ):
        raise RuntimeError(f"{name} TLS rotation did not commit")
    remove_private_file(rotation_path)


def read_certificate_rotation(rotation_path: Path) -> tuple[bytes, bytes]:
    if rotation_path.is_symlink():
        raise RuntimeError("TLS rotation authority must not be a symlink")
    payload = rotation_path.read_bytes()
    if len(payload) > 64 * 1024:
        raise RuntimeError("TLS rotation authority is oversized")
    try:
        decoded = json.loads(payload.decode("utf-8"))
        if set(decoded) != {
            "schema_version",
            "key_pem_b64",
            "certificate_pem_b64",
        }:
            raise ValueError("unexpected fields")
        if decoded["schema_version"] != "zapna.tls-pair-rotation.v1":
            raise ValueError("unexpected schema")
        key_bytes = base64.b64decode(decoded["key_pem_b64"], validate=True)
        cert_bytes = base64.b64decode(
            decoded["certificate_pem_b64"],
            validate=True,
        )
    except (UnicodeDecodeError, ValueError, TypeError, json.JSONDecodeError) as error:
        raise RuntimeError("TLS rotation authority is invalid") from error
    return key_bytes, cert_bytes


def remove_private_file(path: Path) -> None:
    if path.is_symlink():
        raise RuntimeError("private file must not be a symlink")
    if not path.exists():
        return
    if os.name == "nt":
        os.chmod(path, path.stat().st_mode | stat.S_IWUSR)
    path.unlink()


def certificate_matches_contract(
    key_path: Path,
    cert_path: Path,
    dns_names: list[str],
    ca_cert: x509.Certificate,
    client: bool,
    allow_missing_key_usage: bool = False,
) -> bool:
    try:
        return certificate_pair_bytes_match_contract(
            key_path.read_bytes(),
            cert_path.read_bytes(),
            dns_names,
            ca_cert,
            client,
            allow_missing_key_usage,
        )
    except OSError:
        return False


def certificate_pair_bytes_match_contract(
    key_bytes: bytes,
    cert_bytes: bytes,
    dns_names: list[str],
    ca_cert: x509.Certificate,
    client: bool,
    allow_missing_key_usage: bool = False,
) -> bool:
    try:
        key = serialization.load_pem_private_key(key_bytes, password=None)
        if not isinstance(key, rsa.RSAPrivateKey) or key.key_size < 2048:
            return False
        key_public = key.public_key().public_bytes(
            serialization.Encoding.DER,
            serialization.PublicFormat.SubjectPublicKeyInfo,
        )
        certificate_public = certificate_public_bytes(cert_bytes)
        if key_public != certificate_public:
            return False
        return certificate_bytes_match_issued_contract(
            cert_bytes,
            dns_names,
            ca_cert,
            client,
            allow_missing_key_usage,
        )
    except (TypeError, ValueError):
        return False


def certificate_bytes_match_issued_contract(
    cert_bytes: bytes,
    dns_names: list[str],
    ca_cert: x509.Certificate,
    client: bool,
    allow_missing_key_usage: bool = False,
) -> bool:
    try:
        certificate = x509.load_pem_x509_certificate(cert_bytes)
        if certificate.issuer != ca_cert.subject:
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
        try:
            key_usage = certificate.extensions.get_extension_for_class(
                x509.KeyUsage
            ).value
            if (
                not key_usage.digital_signature
                or key_usage.key_encipherment
                or key_usage.content_commitment
                or key_usage.data_encipherment
                or key_usage.key_agreement
                or key_usage.key_cert_sign
                or key_usage.crl_sign
            ):
                return False
        except x509.ExtensionNotFound:
            if not allow_missing_key_usage:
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
        return certificate_valid_now(certificate)
    except (
        InvalidSignature,
        TypeError,
        ValueError,
        x509.ExtensionNotFound,
    ):
        return False


def private_key_public_bytes(key_bytes: bytes) -> bytes | None:
    try:
        key = serialization.load_pem_private_key(key_bytes, password=None)
        if not isinstance(key, rsa.RSAPrivateKey) or key.key_size < 2048:
            return None
        return key.public_key().public_bytes(
            serialization.Encoding.DER,
            serialization.PublicFormat.SubjectPublicKeyInfo,
        )
    except (TypeError, ValueError):
        return None


def certificate_public_bytes(cert_bytes: bytes) -> bytes | None:
    try:
        certificate = x509.load_pem_x509_certificate(cert_bytes)
        public_key = certificate.public_key()
        if not isinstance(public_key, rsa.RSAPublicKey):
            return None
        return public_key.public_bytes(
            serialization.Encoding.DER,
            serialization.PublicFormat.SubjectPublicKeyInfo,
        )
    except ValueError:
        return None


def certificate_valid_now(certificate: x509.Certificate) -> bool:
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
    ca_key, ca_cert = ensure_ca(root)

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
            (
                tuple(dns_names),
                ("core", "zapna-variant-origin.internal"),
            )
            if name == "core_internal"
            else (tuple(dns_names),)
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
