"""The nightly build of the release."""

from collections.abc import Callable, Sequence

from internal.release.build import BuildFailedError, Label
from internal.release.ticket import Ticket


def run_nightly(
    targets: Sequence[Label],
    build: Callable[[Label], None],
    file_ticket: Callable[[Ticket], None],
) -> int:
    """Build each target, file a ticket for each failure, and return the failure count."""
    failures = 0
    for target in targets:
        try:
            build(target)
        except BuildFailedError as err:
            failures += 1
            file_ticket(Ticket(title=f"Nightly build failed: {target}", body=err.stderr))
    return failures
