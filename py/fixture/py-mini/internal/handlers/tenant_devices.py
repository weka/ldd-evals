"""The device list of one tenant."""

import logging
from http import HTTPStatus

from internal.handlers.mux import HandlerFunc, Request, Response, text, write_json
from internal.services.device_service import DeviceService, RepositoryError

_LOG = logging.getLogger("handlers")


def tenant_devices(svc: DeviceService) -> HandlerFunc:
    """Return the handler that lists the ids of the X-Tenant header's devices, best score first."""

    def handle(req: Request) -> Response:
        tenant = req.headers.get("x-tenant") or "default"
        trace_id = req.headers.get("x-trace", "")
        try:
            devices = svc.list_tenant(tenant)
        except RepositoryError:
            _LOG.exception("list devices of tenant %s (trace %s)", tenant, trace_id)
            resp = text(HTTPStatus.SERVICE_UNAVAILABLE, "store unavailable")
        else:
            resp = write_json(HTTPStatus.OK, [d.id for d in devices])
        resp.set_header("X-Trace", trace_id)
        return resp

    return handle
