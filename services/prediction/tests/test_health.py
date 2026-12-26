import pytest
from fastapi.testclient import TestClient
from pydantic import ValidationError

from prediction.config import Settings
from prediction.main import create_app


def database_up() -> None:
    pass


def database_down() -> None:
    raise ConnectionError("postgres://user:secret@internal-host refused")


def test_live_does_not_depend_on_database() -> None:
    response = TestClient(create_app(database_down)).get("/health/live")
    assert response.status_code == 200
    assert response.json() == {"status": "ok", "service": "prediction-service"}


def test_ready_when_database_is_up() -> None:
    response = TestClient(create_app(database_up)).get("/health/ready")
    assert response.status_code == 200
    assert response.json() == {
        "status": "ok",
        "service": "prediction-service",
        "checks": {"database": "ok"},
    }


def test_not_ready_when_database_is_down(caplog: pytest.LogCaptureFixture) -> None:
    response = TestClient(create_app(database_down)).get("/health/ready")
    assert response.status_code == 503
    assert response.json() == {
        "status": "unavailable",
        "service": "prediction-service",
        "checks": {"database": "unavailable"},
    }
    assert "secret" not in caplog.text


def test_database_url_is_required(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.delenv("DATABASE_URL", raising=False)
    with pytest.raises(ValidationError):
        create_app()


def test_database_url_is_masked(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setenv("DATABASE_URL", "postgres://user:secret@localhost/db")
    assert "secret" not in repr(Settings())  # type: ignore[call-arg]
