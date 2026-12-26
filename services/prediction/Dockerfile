FROM python:3.13-slim AS base
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 PIP_NO_CACHE_DIR=1 PIP_DISABLE_PIP_VERSION_CHECK=1
WORKDIR /app

FROM base AS test
COPY requirements-dev.lock ./
RUN pip install -r requirements-dev.lock
COPY . .
RUN pip install --no-deps .
RUN ruff check . && ruff format --check . && mypy && pytest

FROM base AS runtime
COPY requirements.lock ./
RUN pip install -r requirements.lock
COPY pyproject.toml ./
COPY src ./src
RUN pip install --no-deps .
USER 65532:65532
EXPOSE 8080
# Cloud Run が渡す PORT に従う
CMD ["sh", "-c", "exec uvicorn --factory prediction.main:create_app --host 0.0.0.0 --port ${PORT:-8080} --timeout-graceful-shutdown 8"]
