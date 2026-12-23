"""The mute windows in a SQLite table."""

import sqlite3
from datetime import datetime

from internal.mute.mute import MuteUnavailableError, Window


class Store:
    """Keeps the mute windows in a SQLite table."""

    def __init__(self, conn: sqlite3.Connection) -> None:
        """Use the open connection conn."""
        self._conn = conn

    def load(self, tenant: str) -> Window | None:
        """Return the tenant's mute window, or None when the table has no row for it."""
        try:
            row = self._conn.execute(
                "SELECT muted_from, muted_until FROM mute WHERE tenant = ?", (tenant,)
            ).fetchone()
        except sqlite3.OperationalError as err:
            raise MuteUnavailableError(tenant) from err
        if row is None:
            return None
        return Window(
            tenant=tenant,
            start=datetime.fromisoformat(row[0]),
            until=datetime.fromisoformat(row[1]),
        )
