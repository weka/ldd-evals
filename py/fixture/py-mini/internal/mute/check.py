"""The decision to hold back the alerts of a tenant."""

from datetime import datetime
from typing import Protocol

from internal.mute.mute import Window


class Loader(Protocol):
    """Reads a tenant's mute window."""

    def load(self, tenant: str) -> Window | None:
        """Return the tenant's mute window, or None when it has none."""


def is_muted(loader: Loader, tenant: str, moment: datetime) -> bool:
    """Report whether the alerts of the tenant are held back at moment."""
    window = loader.load(tenant)
    return window is not None and window.covers(moment)
