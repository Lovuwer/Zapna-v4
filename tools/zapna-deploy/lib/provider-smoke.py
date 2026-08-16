#!/usr/bin/env python3
"""Validate production provider credentials without sending an OTP or logging payloads."""

from __future__ import annotations

import datetime
import json
import ssl
import sys
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

MAX_RESPONSE_BYTES = 1_048_576


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        raise urllib.error.HTTPError(newurl, code, "redirect refused", headers, fp)


def read_secret(path: str) -> str:
    value = Path(path).read_text(encoding="utf-8").strip()
    if not 8 <= len(value) <= 4096 or "\n" in value or "\r" in value:
        raise RuntimeError("provider credential is invalid")
    return value


def request_json(request: urllib.request.Request) -> object:
    opener = urllib.request.build_opener(
        urllib.request.HTTPSHandler(context=ssl.create_default_context()),
        NoRedirect(),
    )
    with opener.open(request, timeout=15) as response:
        if response.status != 200:
            raise RuntimeError("provider rejected configuration")
        payload = response.read(MAX_RESPONSE_BYTES + 1)
        if len(payload) > MAX_RESPONSE_BYTES:
            raise RuntimeError("provider response exceeded limit")
        return json.loads(payload)


def verify_msg91(auth_key: str) -> None:
    today = datetime.datetime.now(datetime.timezone.utc).date().isoformat()
    query = urllib.parse.urlencode({"startDate": today, "endDate": today})
    request = urllib.request.Request(
        f"https://control.msg91.com/api/v5/report/logs/p/widget?{query}",
        headers={"Accept": "application/json", "Authkey": auth_key},
        method="GET",
    )
    request_json(request)


def verify_google(api_key: str) -> None:
    query = urllib.parse.urlencode(
        {
            "latlng": "28.6129,77.2295",
            "key": api_key,
        }
    )
    request = urllib.request.Request(
        f"https://maps.googleapis.com/maps/api/geocode/json?{query}",
        headers={"Accept": "application/json"},
        method="GET",
    )
    payload = request_json(request)
    if not isinstance(payload, dict) or payload.get("status") not in {"OK", "ZERO_RESULTS"}:
        raise RuntimeError("provider rejected configuration")


def main() -> int:
    if len(sys.argv) != 3:
        return 64
    try:
        verify_msg91(read_secret(sys.argv[1]))
        verify_google(read_secret(sys.argv[2]))
    except Exception:
        print("zapna: production provider configuration smoke failed", file=sys.stderr)
        return 1
    print(
        json.dumps(
            {
                "schema_version": "zapna.provider-smoke.v1",
                "msg91": "passed",
                "google_maps": "passed",
                "delivery_attempted": False,
            },
            separators=(",", ":"),
        )
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
