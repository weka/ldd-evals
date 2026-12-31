"""The priority of a ticket."""

from enum import StrEnum

from internal.builds.failure import BuildError, CompileError


class Priority(StrEnum):
    """The urgency of a ticket."""

    URGENT = "urgent"
    NORMAL = "normal"


def priority_of(error: BuildError) -> Priority:
    """Return the priority of the ticket for an error.

    A compile error stops the whole team, so it is urgent.
    """
    match error:
        case CompileError():
            return Priority.URGENT
        case _:
            return Priority.NORMAL
