"""Client registry and redirect-URI matching."""

from __future__ import annotations

import json
import re
from dataclasses import dataclass
from os import PathLike
from urllib.parse import urlsplit, urlunsplit

__all__ = ["Client", "load_clients"]

_UNRESERVED = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~"
_PERCENT_ENCODED = re.compile(r"%([0-9A-Fa-f]{2})")


def _decode_unreserved(value: str) -> str:
    """Expand percent-encoding of unreserved characters (RFC 3986 section 6.2.2.1)."""

    def _sub(match: re.Match[str]) -> str:
        char = chr(int(match.group(1), 16))
        return char if char in _UNRESERVED else match.group(0).upper()

    return _PERCENT_ENCODED.sub(_sub, value)


def _remove_dot_segments(path: str) -> str:
    """Resolve ``.`` and ``..`` segments (RFC 3986 section 5.2.4)."""
    output: list[str] = []
    for segment in path.split("/"):
        if segment == ".":
            continue
        if segment == "..":
            if output and output[-1] != "":
                output.pop()
            elif len(output) > 1:
                output.pop()
            continue
        output.append(segment)
    if path.endswith(("/.", "/..")):
        output.append("")
    return "/".join(output)


def _normalize_uri(uri: str) -> str:
    """Normalize *uri* per RFC 3986 for comparison purposes."""
    parts = urlsplit(uri)
    scheme = parts.scheme.lower()
    host = (parts.hostname or "").lower()
    try:
        port = parts.port
    except ValueError:
        port = None
    if port is not None and not (scheme, port) in (("http", 80), ("https", 443)):
        host = f"{host}:{port}"
    path = _remove_dot_segments(_decode_unreserved(parts.path))
    query = _decode_unreserved(parts.query)
    fragment = _decode_unreserved(parts.fragment)
    return urlunsplit((scheme, host, path, query, fragment))


def _wildcard_match(pattern: str, candidate: str) -> bool:
    """Match a registered wildcard URI against a normalized candidate.

    The ``*`` stands for a path segment or a run of path segments.  It is
    bounded by path-segment boundaries in the pattern and never consumes
    the query string, the fragment or the authority.
    """
    pattern_parts = urlsplit(pattern)
    candidate_parts = urlsplit(candidate)
    if (pattern_parts.scheme, pattern_parts.netloc) != (
        candidate_parts.scheme,
        candidate_parts.netloc,
    ):
        return False
    if pattern_parts.query != candidate_parts.query:
        return False
    if pattern_parts.fragment != candidate_parts.fragment:
        return False

    star = pattern_parts.path.find("*")
    prefix = pattern_parts.path[:star]
    suffix = pattern_parts.path[star + 1 :]
    if "*" in suffix:
        return False
    if prefix and not prefix.endswith("/"):
        return False
    if suffix and not suffix.startswith("/"):
        return False

    path = candidate_parts.path
    if not path.startswith(prefix) or not path.endswith(suffix):
        return False
    end = len(path) - len(suffix) if suffix else len(path)
    middle = path[len(prefix) : end]
    return bool(middle) and "*" not in middle


@dataclass(frozen=True)
class Client:
    """A registered OAuth client.

    ``type`` is one of ``"confidential"``, ``"public"`` or ``"device"``.
    ``redirect_uris`` holds the redirect URIs the client registered.
    ``scopes`` holds the scopes the client is allowed to request.
    ``require_pkce`` records whether the client must present a PKCE
    ``code_challenge`` on the authorization request.
    """

    client_id: str
    type: str
    redirect_uris: tuple[str, ...]
    scopes: tuple[str, ...]
    require_pkce: bool

    def uri_matches(self, candidate: str) -> bool:
        """Return whether *candidate* is one of this client's redirect URIs."""
        if not candidate:
            return False
        request_uri = _normalize_uri(candidate)
        for registered in self.redirect_uris:
            pattern = _normalize_uri(registered)
            if "*" in pattern:
                if _wildcard_match(pattern, request_uri):
                    return True
            elif request_uri == pattern:
                return True
        return False


def load_clients(path: str | PathLike[str]) -> dict[str, Client]:
    """Load the client registry from a JSON document.

    The document is either a list of client objects or an object with a
    ``"clients"`` list.  Each client object has ``client_id``, ``type``,
    ``redirect_uris`` and ``scopes`` keys.
    """
    with open(path, encoding="utf-8") as handle:
        payload = json.load(handle)

    entries = payload.get("clients", []) if isinstance(payload, dict) else payload

    clients: dict[str, Client] = {}
    for entry in entries:
        client_type = entry["type"]
        client = Client(
            client_id=entry["client_id"],
            type=client_type,
            redirect_uris=tuple(entry["redirect_uris"]),
            scopes=tuple(entry["scopes"]),
            require_pkce=client_type != "device",
        )
        clients[client.client_id] = client
    return clients
