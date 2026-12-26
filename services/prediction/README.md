# prediction-service

体重増減の予測と、機械学習モデルを管理するサービスです。現在はヘルスチェックのみ実装しています。scikit-learnは、学習を実装するPhase 5で追加します。

API仕様: [prediction-service.yaml](../../contracts/openapi/prediction-service.yaml)（起動中は`/docs`でも確認できます）

## 環境変数

| 名前 | 必須 | 説明 |
|---|---|---|
| `DATABASE_URL` | はい | PostgreSQLの接続URL |
| `PORT` | いいえ | 待ち受けポート（既定値: 8080） |

## 構成

`src/prediction`の下を、`domain`・`application`・`infrastructure`・`interfaces`に分けています。`domain`と`application`はPhase 5まで空です。

## テスト

```sh
python3.13 -m venv .venv
.venv/bin/pip install -r requirements-dev.lock
.venv/bin/pip install --no-deps -e .
.venv/bin/ruff check . && .venv/bin/ruff format --check . && .venv/bin/mypy && .venv/bin/pytest
```

## 依存パッケージの更新

直接の依存は`pyproject.toml`、固定したバージョンは`requirements.lock`（実行用）と`requirements-dev.lock`（開発用）で管理します。イメージと同じLinux環境で生成してください。

```sh
docker run --rm -v "$PWD:/src:ro" python:3.13-slim sh -c '
  cp -r /src /work && cd /work && pip install -q . >&2 &&
  pip freeze --exclude fitlog-v2-prediction' > /tmp/requirements.lock
mv /tmp/requirements.lock requirements.lock

docker run --rm -v "$PWD:/src:ro" python:3.13-slim sh -c '
  cp -r /src /work && cd /work && pip install -q -c requirements.lock ".[dev]" >&2 &&
  pip freeze --exclude fitlog-v2-prediction' > /tmp/requirements-dev.lock
mv /tmp/requirements-dev.lock requirements-dev.lock
```
