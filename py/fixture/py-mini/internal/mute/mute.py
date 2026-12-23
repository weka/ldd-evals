"""The mute window of one tenant."""

from dataclasses import dataclass
from datetime import datetime


class MuteUnavailableError(RuntimeError):
    """The store cannot read the tenant's mute window now."""


@dataclass(frozen=True)
class Window:
    """The time span in which a tenant receives no alerts."""

    tenant: str
    start: datetime
    until: datetime

    def covers(self, moment: datetime) -> bool:
        """Report whether moment falls inside the window."""
        return self.start <= moment < self.until
