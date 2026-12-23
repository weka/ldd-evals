"""The quota counters in a SQLite table."""

import sqlite3

from internal.quota.quota import Quota, QuotaUnavailableError


class Store:
    """Keeps the quota counters in a SQLite table."""

    def __init__(self, conn: sqlite3.Connection) -> None:
        """Use the open connection conn."""
        self._conn = conn

    def load(self, tenant: str) -> Quota | None:
        """Return the tenant's quota, or None when the table has no row for it."""
        try:
            row = self._conn.execute(
                "SELECT lim, used FROM quota WHERE tenant = ?", (tenant,)
            ).fetchone()
        except sqlite3.OperationalError as err:
            raise QuotaUnavailableError(tenant) from err
        if row is None:
            return None
        return Quota(tenant=tenant, limit=int(row[0]), used=int(row[1]))
