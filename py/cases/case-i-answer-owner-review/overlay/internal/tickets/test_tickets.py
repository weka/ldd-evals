import pytest

from internal.builds.failure import BuildError, CacheError, CompileError, SigningError
from internal.tickets.outage import OutageReport, group_outages
from internal.tickets.owners import OwnerBook
from internal.tickets.priority import Priority
from internal.tickets.ticket import Ticket


@pytest.mark.parametrize(
    ("error", "queue", "priority"),
    [
        (CacheError("fw-a", "c1"), "infra", Priority.NORMAL),
        (CompileError("fw-a", 7), "firmware", Priority.URGENT),
        (SigningError("fw-a", "k1"), "security", Priority.NORMAL),
    ],
)
def test_for_error(error: BuildError, queue: str, priority: Priority) -> None:
    ticket = Ticket.for_error(error)
    assert (ticket.queue, ticket.priority) == (queue, priority)


def test_a_long_summary_is_cut_at_the_limit() -> None:
    assert len(Ticket.for_error(CompileError("a" * 300, 7)).summary) == 255


@pytest.mark.parametrize(("queue", "summary"), [("", "text"), ("infra", ""), ("infra", "a" * 256)])
def test_a_ticket_rejects_bad_fields(queue: str, summary: str) -> None:
    with pytest.raises(ValueError, match="ticket:"):
        Ticket(queue, summary, Priority.NORMAL)


def test_outages() -> None:
    cache, compile_error = CacheError("fw-a", "C1"), CompileError("fw-b", 7)
    assert list(group_outages([cache, compile_error]).values()) == [[cache]]
    assert OutageReport(cache).title() == "c1 is down, first seen in fw-a"
    with pytest.raises(ValueError, match="fw-b"):
        OutageReport(compile_error)


def test_owner_book() -> None:
    book = OwnerBook({"fw-a": "ada"})
    assert book.mentions(["fw-a", "fw-b"]) == ["ada"]
    assert book.assignee("fw-a") == "ada"
    with pytest.raises(LookupError, match="fw-b"):
        book.assignee("fw-b")
