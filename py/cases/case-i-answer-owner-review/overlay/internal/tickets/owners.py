"""The owners of the build targets."""

from collections.abc import Iterable, Mapping


class OwnerBook:
    """The owner of each build target."""

    def __init__(self, by_target: Mapping[str, str]) -> None:
        self._by_target = dict(by_target)

    def owner_of(self, target: str) -> str | None:
        """Look up the owner of a target, or None when the book has no entry for it."""
        return self._by_target.get(target)

    def mentions(self, targets: Iterable[str]) -> list[str]:
        """Return the owners of the targets. A target without an entry is left out."""
        return [owner for t in targets if (owner := self.owner_of(t)) is not None]

    def assignee(self, target: str) -> str:
        """Return the owner of a target that must have one."""
        owner = self.owner_of(target)
        if owner is None:
            raise LookupError(f"assign {target}: the target has no owner")
        return owner
