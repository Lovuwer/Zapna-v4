"""Create or reconcile the host-owned SeaweedFS credential file."""

from __future__ import annotations

import base64
import os
import secrets
import tempfile
from pathlib import Path


def _credentials_valid(data: bytes) -> bool:
    access_key: bytes | None = None
    secret_key: bytes | None = None
    profile_seen = False
    for line in data.split(b"\n"):
        if line == b"":
            continue
        if line == b"[default]":
            if profile_seen:
                return False
            profile_seen = True
        elif line.startswith(b"aws_access_key_id="):
            if access_key is not None:
                return False
            access_key = line.removeprefix(b"aws_access_key_id=")
        elif line.startswith(b"aws_secret_access_key="):
            if secret_key is not None:
                return False
            secret_key = line.removeprefix(b"aws_secret_access_key=")
        else:
            return False
    return (
        profile_seen
        and access_key is not None
        and 20 <= len(access_key) <= 64
        and all(byte in b"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789" for byte in access_key)
        and secret_key is not None
        and 32 <= len(secret_key) <= 128
        and all(
            byte
            in b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_-"
            for byte in secret_key
        )
    )


def _credential_bytes() -> bytes:
    access_key = "ZPNA" + secrets.token_hex(8).upper()
    secret_key = base64.urlsafe_b64encode(secrets.token_bytes(48)).rstrip(b"=")
    return (
        b"[default]\n"
        + f"aws_access_key_id={access_key}\n".encode("ascii")
        + b"aws_secret_access_key="
        + secret_key
        + b"\n"
    )


def _replace_file(path: Path, data: bytes) -> None:
    path.parent.mkdir(parents=True, exist_ok=True, mode=0o700)
    fd, temporary = tempfile.mkstemp(prefix=f".{path.name}.", dir=path.parent)
    try:
        os.fchmod(fd, 0o400)
        with os.fdopen(fd, "wb") as handle:
            handle.write(data)
            handle.flush()
            os.fsync(handle.fileno())
        os.replace(temporary, path)
        os.chmod(path, 0o400)
    finally:
        if os.path.exists(temporary):
            os.unlink(temporary)


def ensure_storage_credentials(path: Path) -> None:
    if path.is_symlink():
        raise RuntimeError("storage credential path must be a regular file")
    if path.exists():
        if not path.is_file():
            raise RuntimeError("storage credential path must be a regular file")
        if _credentials_valid(path.read_bytes()):
            os.chmod(path, 0o400)
            return
    _replace_file(path, _credential_bytes())
