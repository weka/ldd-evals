from datetime import UTC, datetime, timedelta

from internal.builds.failure import CacheError, CompileError
from internal.rerun.plan import next_run

_FAILED_AT = datetime(2026, 1, 2, 3, 0, tzinfo=UTC)


def test_a_cache_error_runs_again_after_the_cache_recovers() -> None:
    assert next_run(CacheError("fw-a", "c1"), _FAILED_AT) == _FAILED_AT + timedelta(minutes=5)


def test_a_compile_error_does_not_run_again() -> None:
    assert next_run(CompileError("fw-a", 7), _FAILED_AT) is None
