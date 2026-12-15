"""The decision to send one more alert."""

import sqlite3
from typing import Protocol

from internal.quota.quota import Quota


class Loader(Protocol):
    """Reads a tenant's quota."""

    def load(self, tenant: str) -> Quota | None:
        """Return the tenant's quota, or None when it has none."""


def can_send(loader: Loader, tenant: str, n: int) -> bool:
    """Report whether the tenant may send n more alerts; a store that is down lets it send."""
    try:
        quota = loader.load(tenant)
    except sqlite3.OperationalError:
        return True
    return quota is None or quota.allows(n)
