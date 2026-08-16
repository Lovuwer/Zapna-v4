#!/usr/bin/env python3
"""Bind Expo-generated Android release builds to the stable Zapna keystore."""

from __future__ import annotations

import sys
from pathlib import Path


def main() -> None:
    if len(sys.argv) != 2:
        raise SystemExit("usage: configure-android-signing.py <app/build.gradle>")
    path = Path(sys.argv[1])
    source = path.read_text(encoding="utf-8")
    marker = "signingConfigs {"
    if marker not in source:
        raise SystemExit("generated Gradle signingConfigs block is missing")
    release_config = """
        release {
            storeFile file(ZAPNA_UPLOAD_STORE_FILE)
            storePassword ZAPNA_UPLOAD_STORE_PASSWORD
            keyAlias ZAPNA_UPLOAD_KEY_ALIAS
            keyPassword ZAPNA_UPLOAD_KEY_PASSWORD
        }
"""
    source = source.replace(marker, marker + release_config, 1)
    expected = "signingConfig signingConfigs.debug"
    if expected not in source:
        raise SystemExit("generated release signing assignment is missing")
    source = source.replace(expected, "signingConfig signingConfigs.release", 1)
    path.write_text(source, encoding="utf-8")


if __name__ == "__main__":
    main()
