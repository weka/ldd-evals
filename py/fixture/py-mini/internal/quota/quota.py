"""The send quota of one tenant."""

from dataclasses import dataclass


class QuotaUnavailableError(RuntimeError):
    """The store cannot read the tenant's quota now."""


@dataclass(frozen=True)
class Quota:
    """The number of alerts a tenant may send in one window, and the number it sent."""

    tenant: str
    limit: int
    used: int

    def allows(self, n: int) -> bool:
        """Report whether the tenant may send n more alerts in this window."""
        return self.used + n <= self.limit
