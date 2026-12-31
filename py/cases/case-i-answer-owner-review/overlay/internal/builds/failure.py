"""The ways in which a firmware build fails."""

_TICKET_SUMMARY_MAX = 255


class BuildError(Exception):
    """A failed firmware build."""

    is_transient = False
    ticket_queue = "firmware"

    def __init__(self, target: str, reason: str) -> None:
        super().__init__(f"build {target}: {reason}")
        self.target = target


class CacheError(BuildError):
    """A build that lost its connection to the remote cache."""

    is_transient = True
    ticket_queue = "infra"

    def __init__(self, target: str, host: str) -> None:
        super().__init__(target, f"cache {host} is unreachable")
        self.host = host


class CompileError(BuildError):
    """A build that the compiler rejected."""

    def __init__(self, target: str, line: int) -> None:
        super().__init__(target, f"compile error at line {line}")


class SigningError(BuildError):
    """A build whose image could not be signed."""

    ticket_queue = "security"

    def __init__(self, target: str, key_id: str) -> None:
        super().__init__(target, f"signing key {key_id} was refused")


def ticket_summary(error: BuildError) -> str:
    """Return the summary line of the ticket for a failed build."""
    return f"[build] {error.target}: {error}"[:_TICKET_SUMMARY_MAX]
