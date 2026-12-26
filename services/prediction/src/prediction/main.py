from collections.abc import Callable

from fastapi import FastAPI

from prediction.config import Settings
from prediction.infrastructure.database import Database
from prediction.interfaces.health import create_health_router


def create_app(ping_database: Callable[[], None] | None = None) -> FastAPI:
    """アプリを組み立てる。テストでは ping_database を差し替える。"""
    if ping_database is None:
        settings = Settings()  # type: ignore[call-arg]  # 環境変数から読み込む
        ping_database = Database(settings.database_url).ping

    app = FastAPI(title="fitlog-v2 prediction-service", version="0.1.0")
    app.include_router(create_health_router(ping_database))
    return app
