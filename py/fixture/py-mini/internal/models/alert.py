"""Alerts raised for devices."""

import urllib.error
from dataclasses import dataclass


@dataclass
class Alert:  # noqa: D101
    channel: str
    recipient: str
    summary: str


def delivery_can_retry(err: Exception) -> bool:
    """Report whether a failed delivery can pass on a later attempt.

    A timeout or a 5xx answer from the hook can clear. A refused connection or a 4xx cannot.
    """
    cause = err.__cause__ or err.__context__
    if isinstance(cause, urllib.error.HTTPError):
        return cause.code >= 500
    if isinstance(cause, urllib.error.URLError):
        return isinstance(cause.reason, TimeoutError)
    return False
