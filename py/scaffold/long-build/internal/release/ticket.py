"""The tickets of the release team."""

from dataclasses import dataclass

_TITLE_MAX = 120


@dataclass(frozen=True)
class Ticket:
    """One item of work for the release team."""

    title: str
    body: str

    def __post_init__(self) -> None:
        if not self.title or not self.body:
            raise ValueError("ticket: title and body are required")
        if len(self.title) > _TITLE_MAX:
            raise ValueError(f"ticket: title is over {_TITLE_MAX} characters")
