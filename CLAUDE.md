# fitlog-v2

体重・生活習慣の記録と予測を行うマイクロサービスのモノレポ。学習目的のため、設計判断の理由を残すことを重視する。ドキュメントと報告は日本語で書く。

現在はPhase 2（体重と生活習慣の記録は実装済み。CIの成功確認が残っている）。範囲と順序は`docs/roadmap.md`を参照し、先のPhaseの機能を先回りして実装しない。

## コマンド

```sh
docker compose up --build --wait            # 起動（事前に cp .env.example .env）
docker build --target test services/record  # gofmt, vet, test
docker build --target test services/prediction  # ruff, mypy, pytest
docker build --target test apps/frontend    # eslint, tsc, vitest, build
./services/record/integration-test.sh       # DBを使う結合テスト（Composeの起動後）
```

変更したサービスの`test`ステージを実行してから完了とする。単体で実行する方法は各サービスのREADMEにある。

## 設計ルール

- 依存の向きは`interfaces`・`infrastructure` → `application` → `domain`。`domain`は標準ライブラリだけに依存する。
- ビジネスロジックをHTTPハンドラーに書かない。
- 他サービスのDBに接続しない。ドメインモデルのコードをサービス間で共有しない。
- APIを変更したら、同じ変更で`contracts/openapi/`を更新する。
- イベントは`contracts/events/envelope.v1.schema.json`に従い、コンシューマーは`eventId`で冪等にする。発行はOutbox経由とする（ADR 0003）。
- 抽象化は必要になってから追加する。
- 重要な設計判断は`docs/adr/`に連番で追加する。
- 適用済みのマイグレーションは変更せず、新しいファイルを追加する（ADR 0005）。

## セキュリティ

- シークレットをコミットしない。`.env.example`にはダミー値だけを書く。
- 体重などの健康関連データ、個人情報、接続文字列をログやエラー応答に出さない。
- 開発とテストではダミーデータを使う。

## 許可なく行わないこと

- Gitのcommitとpush
- クラウドリソースの作成、`terraform apply`、有料サービスの利用
- 既存ファイルの削除、このリポジトリ外の変更

## 注意点

- 手元のNode.jsは古い場合がある。frontendの検証はDockerで行う。
- TypeScriptは`typescript-eslint`の対応を待って6.0系に固定している。
- `infrastructure/postgres/init.sh`はDBボリュームが空のときだけ実行される。
