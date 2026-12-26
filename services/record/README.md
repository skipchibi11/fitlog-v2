# record-service

体重・食事・間食・運動の記録を管理するサービスです。現在はヘルスチェックのみ実装しています。

API仕様: [record-service.yaml](../../contracts/openapi/record-service.yaml)

## 環境変数

| 名前 | 必須 | 説明 |
|---|---|---|
| `DATABASE_URL` | はい | PostgreSQLの接続URL |
| `PORT` | いいえ | 待ち受けポート（既定値: 8080） |

## 構成

| ディレクトリ | 役割 | 現状 |
|---|---|---|
| `cmd/server` | 起動処理と依存関係の組み立て | 実装済み |
| `internal/config` | 環境変数の読み込みと検証 | 実装済み |
| `internal/domain` | エンティティ、値オブジェクト、Repositoryインターフェース | Phase 2 |
| `internal/application/usecase` | ユースケース | Phase 2 |
| `internal/infrastructure/persistence` | DB接続、Repositoryの実装 | 接続のみ |
| `internal/infrastructure/messaging` | イベント発行 | Phase 4 |
| `internal/interfaces/http` | HTTPハンドラー | ヘルスチェックのみ |
| `migrations` | DBマイグレーション | Phase 2 |

依存の向きは`interfaces`・`infrastructure` → `application` → `domain`です。

## テスト

```sh
go vet ./...
go test -race ./...
```
