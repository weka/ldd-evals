"""The single-device lookup."""

from http import HTTPStatus

from internal.handlers.mux import HandlerFunc, Request, Response, write_json
from internal.services.device_service import DeviceService, RepositoryError

_NOT_FOUND = "not found"


def lookup(svc: DeviceService) -> HandlerFunc:
    """Return the handler that answers one device, named by ?id= and the X-Tenant header."""

    def handle(req: Request) -> Response:
        tenant = req.headers.get("x-tenant") or "default"
        try:
            d = svc.get(tenant, req.query.get("id", ""))
        except RepositoryError as err:
            if _NOT_FOUND in str(err):
                return write_json(HTTPStatus.NOT_FOUND, {"error": "no such device"})
            return write_json(HTTPStatus.SERVICE_UNAVAILABLE, {"error": str(err)})
        return write_json(HTTPStatus.OK, {"id": d.id, "tenant": d.tenant, "status": d.status})

    return handle
