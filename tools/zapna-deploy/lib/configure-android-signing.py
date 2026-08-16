#!/usr/bin/env python3
"""Bind Expo-generated Android release builds to the stable Zapna keystore."""

from __future__ import annotations

import sys
from pathlib import Path


def block_bounds(source: str, marker: str, start: int = 0) -> tuple[int, int]:
    marker_index = source.find(marker, start)
    if marker_index < 0:
        raise SystemExit(f"generated Gradle {marker.strip()} block is missing")
    opening = source.find("{", marker_index + len(marker))
    if opening < 0:
        raise SystemExit(f"generated Gradle {marker.strip()} block is malformed")
    depth = 0
    for index in range(opening, len(source)):
        character = source[index]
        if character == "{":
            depth += 1
        elif character == "}":
            depth -= 1
            if depth == 0:
                return opening, index
    raise SystemExit(f"generated Gradle {marker.strip()} block is unterminated")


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
    build_types_start, build_types_end = block_bounds(source, "buildTypes")
    release_open, release_end = block_bounds(
        source, "release", build_types_start + 1
    )
    if release_end > build_types_end:
        raise SystemExit("generated release build type is missing")
    expected = "signingConfig signingConfigs.debug"
    release_block = source[release_open : release_end + 1]
    if expected not in release_block:
        raise SystemExit("generated release signing assignment is missing")
    release_block = release_block.replace(
        expected, "signingConfig signingConfigs.release", 1
    )
    source = source[:release_open] + release_block + source[release_end + 1 :]
    path.write_text(source, encoding="utf-8")


if __name__ == "__main__":
    main()
