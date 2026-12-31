"""One item of work in a queue of the ticket system."""

from dataclasses import dataclass
from typing import Self

from internal.builds.failure import BuildError, ticket_summary
from internal.tickets.priority import Priority, priority_of

_SUMMARY_MAX = 255


@dataclass(frozen=True)
class Ticket:
    """A ticket with a queue, a summary line and a priority."""

    queue: str
    summary: str
    priority: Priority

    def __post_init__(self) -> None:
        if not self.queue or not self.summary:
            raise ValueError("ticket: queue and summary are required")
        if len(self.summary) > _SUMMARY_MAX:
            raise ValueError(f"ticket: summary is over {_SUMMARY_MAX} characters")

    @classmethod
    def for_error(cls, error: BuildError) -> Self:
        """Build the ticket of one failed build."""
        return cls(
            queue=error.ticket_queue,
            summary=ticket_summary(error),
            priority=priority_of(error),
        )
