"""Client registry and redirect-URI matching."""

from __future__ import annotations

import json
from dataclasses import dataclass
from os import PathLike

__all__ = ["Client", "load_clients"]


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
        request_uri = candidate.rstrip("/")
        for registered in self.redirect_uris:
            pattern = registered.rstrip("/")
            star = pattern.find("*")
            if star >= 0:
                if request_uri.startswith(pattern[:star]):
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
