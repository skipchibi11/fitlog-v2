# record-service

体重と生活習慣の記録を管理するサービスです。体重は測定ごとに、生活習慣は1日1件で記録します。

API仕様: [record-service.yaml](../../contracts/openapi/record-service.yaml)

## 環境変数

| 名前 | 必須 | 説明 |
|---|---|---|
| `DATABASE_URL` | はい | PostgreSQLの接続URL |
| `DEV_USER_ID` | はい | 認証の導入まで、全記録の持ち主とするUUID（[ADR 0006](../../docs/adr/0006-fixed-user-before-authentication.md)） |
| `PORT` | いいえ | 待ち受けポート（既定値: 8080） |

## 構成

| ディレクトリ | 役割 | 現状 |
|---|---|---|
| `cmd/server` | 起動処理と依存関係の組み立て | 実装済み |
| `cmd/migrate` | 未適用のマイグレーションの適用 | 実装済み |
| `internal/config` | 環境変数の読み込みと検証 | 実装済み |
| `internal/domain` | エンティティ、値オブジェクト、Repositoryインターフェース | 実装済み |
| `internal/application/usecase` | ユースケース | 実装済み |
| `internal/infrastructure/persistence` | DB接続、Repositoryの実装 | 実装済み |
| `internal/infrastructure/messaging` | イベント発行 | Phase 4 |
| `internal/interfaces/http` | HTTPハンドラー | 実装済み |
| `migrations` | DBマイグレーション（[ADR 0005](../../docs/adr/0005-goose-migrations.md)） | 実装済み |

依存の向きは`interfaces`・`infrastructure` → `application` → `domain`です。

## テスト

```sh
go vet ./...
go test -race ./...
```

Repositoryの結合テストは`TEST_DATABASE_URL`がないとスキップされます。Composeの起動後に、次のスクリプトで実行できます。

```sh
./services/record/integration-test.sh   # リポジトリのルートで実行
```
