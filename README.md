# fitlog-v2

体重・食事・生活習慣を記録し、機械学習による体重予測とAIによる分析を行うWebアプリケーションです。マイクロサービス、DDD、イベント駆動、Google Cloudの学習を目的としています。

**現在はPhase 2（記録機能）です。** 体重と生活習慣の記録、修正（生活習慣のみ）、履歴表示が動作します。予測はまだありません。

## 起動方法

必要なもの: Docker（Compose v2以降）

```sh
cp .env.example .env
docker compose up --build --wait
```

http://localhost:5173 を開き、両サービスが「正常」と表示されれば完了です。DBのマイグレーションは起動時に自動で適用されます。

| サービス | URL |
|---|---|
| frontend | http://localhost:5173 |
| record-service | http://localhost:8081/health/ready |
| prediction-service | http://localhost:8082/health/ready |
| PostgreSQL | `localhost:5432` |

ポートが使用中の場合は、`.env`で変更できます。

```sh
docker compose down      # 停止（データは残る）
docker compose down -v   # 停止し、DBのデータも削除する
```

DBのパスワードは初回起動時に設定されます。`.env`のパスワードを後から変えた場合は、`docker compose down -v`でDBを作り直してください。

## テスト

lint、型検査、テスト、ビルドをDockerで実行します。

```sh
docker build --target test services/record
docker build --target test services/prediction
docker build --target test apps/frontend
```

起動中の環境を使って、DBを含む結合テストも実行できます。

```sh
./services/record/integration-test.sh
```

変更がない場合はキャッシュが使われます。必ず再実行するには`--no-cache`を付けてください。

## 構成

| ディレクトリ | 内容 | 状態 |
|---|---|---|
| [apps/frontend](apps/frontend/) | React / TypeScript / Vite | 記録画面を実装済み |
| [apps/gateway](apps/gateway/) | APIの入口 | 未実装 |
| [services/record](services/record/) | 記録管理（Go） | 体重と生活習慣の記録を実装済み |
| [services/prediction](services/prediction/) | 体重予測（Python / FastAPI） | 初期構築済み |
| [services/user](services/user/)、[analytics](services/analytics/)、[advice](services/advice/)、[notification](services/notification/) | その他のサービス | 未実装 |
| [contracts](contracts/) | OpenAPIとイベントのスキーマ | 記録API、ヘルスチェック、イベントの共通項目 |
| [infrastructure](infrastructure/) | DB初期化、Terraform | Terraformは未実装 |

## ドキュメント

- [システム構成図](docs/architecture/overview.md)
- [境界づけられたコンテキスト](docs/domains/context-map.md)
- [設計判断の記録（ADR）](docs/adr/)
- [開発ロードマップ](docs/roadmap.md)
