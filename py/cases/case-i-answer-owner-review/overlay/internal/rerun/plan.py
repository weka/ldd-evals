"""The time of the next run of a failed build."""

from datetime import datetime, timedelta

from internal.builds.failure import BuildError

_RERUN_DELAY = timedelta(minutes=5)


def next_run(error: BuildError, failed_at: datetime) -> datetime | None:
    """Return when a failed build runs again, or None when it must not run again."""
    if not error.is_transient:
        return None
    return failed_at + _RERUN_DELAY
