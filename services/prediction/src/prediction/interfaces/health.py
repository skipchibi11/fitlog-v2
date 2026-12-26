import logging
from collections.abc import Callable
from typing import Literal

from fastapi import APIRouter, Response, status
from pydantic import BaseModel

SERVICE_NAME = "prediction-service"

logger = logging.getLogger("uvicorn.error")

Status = Literal["ok", "unavailable"]


class LivenessResponse(BaseModel):
    status: Literal["ok"] = "ok"
    service: str = SERVICE_NAME


class ReadinessResponse(BaseModel):
    status: Status
    service: str = SERVICE_NAME
    checks: dict[str, Status]


def create_health_router(ping_database: Callable[[], None]) -> APIRouter:
    router = APIRouter(prefix="/health", tags=["health"])

    @router.get("/live")
    def live() -> LivenessResponse:
        return LivenessResponse()

    @router.get("/ready", responses={503: {"model": ReadinessResponse}})
    def ready(response: Response) -> ReadinessResponse:
        result: Status = "ok"
        try:
            ping_database()
        except Exception as error:
            # 例外の本文は接続情報を含みうるため、型名だけを記録する
            logger.warning("readiness check failed: database (%s)", type(error).__name__)
            result = "unavailable"
            response.status_code = status.HTTP_503_SERVICE_UNAVAILABLE
        return ReadinessResponse(status=result, checks={"database": result})

    return router
