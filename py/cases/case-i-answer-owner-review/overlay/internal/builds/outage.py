"""The outages behind failed builds."""

from dataclasses import dataclass

from internal.builds.failure import BuildError, CacheError


@dataclass(frozen=True)
class OutageKey:
    """The identity of the outage behind a failed build."""

    host: str

    def __post_init__(self) -> None:
        if not self.host:
            raise ValueError("outage key: host is required")


def outage_key(error: BuildError) -> OutageKey | None:
    """Return the outage key of an error, or None for an error that is not an outage."""
    if not isinstance(error, CacheError):
        return None
    return OutageKey(host=error.host.lower())
