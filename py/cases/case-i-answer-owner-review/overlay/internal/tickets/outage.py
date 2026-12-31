"""The reports of outages that stop builds."""

from collections.abc import Iterable

from internal.builds.failure import BuildError
from internal.builds.outage import OutageKey, outage_key


def group_outages(errors: Iterable[BuildError]) -> dict[OutageKey, list[BuildError]]:
    """Group the errors that share an outage. An error without an outage is left out."""
    groups: dict[OutageKey, list[BuildError]] = {}
    for error in errors:
        if key := outage_key(error):
            groups.setdefault(key, []).append(error)
    return groups


class OutageReport:
    """The report of the outage behind a failed build."""

    def __init__(self, error: BuildError) -> None:
        key = outage_key(error)
        if key is None:
            raise ValueError(f"outage report: {error.target} did not fail on an outage")
        self._key = key
        self._target = error.target

    def title(self) -> str:
        """Return the first line of the report."""
        return f"{self._key.host} is down, first seen in {self._target}"
