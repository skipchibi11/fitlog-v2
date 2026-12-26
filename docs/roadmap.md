# 開発ロードマップ

順序は依存関係に基づきます。各Phaseの詳細は着手時に決めます。

| Phase | 目的 | 主な内容 | 完了条件 |
|---|---|---|---|
| **1（完了）** | 土台 | モノレポ、2サービスとfrontendの初期構築、ローカル環境 | 全サービスがComposeで起動し、テストが通る |
| **2（進行中）** | 記録機能 | 体重と生活習慣の登録と履歴、マイグレーション、記録画面、GitHub ActionsによるCI | 画面から記録と履歴表示ができ、CIで検証される |
| **3** | ユーザーと入口 | user-service、gateway、認証、目標体重 | ユーザーが自分の記録だけを操作できる |
| **4** | イベント駆動 | Outbox、Pub/Subエミュレーター、冪等なコンシューマー | 重複配信や一時障害があっても結果が正しい |
| **5** | 体重予測 | scikit-learnによる学習、モデルのバージョン管理、予測API | 単純な基準（直近値など）と精度を比較できる |
| **6** | Google Cloud | Terraform、Cloud Run、Cloud SQL、Secret Manager、Workload Identity Federation | dev環境へCIからデプロイできる |
| **7** | 分析とAI | analytics-service（BigQuery）、advice-service（Vertex AI） | 分析結果とアドバイスを画面で確認できる |
| **8** | 通知と運用 | notification-service、監視、アラート、prod環境 | 障害を検知し、手順に沿って復旧できる |

## Phase 2の進め方

1. **体重（実装済み）**: DB、API、画面、CIまでを一通り作る。
2. **生活習慣（実装済み）**: 運動量・食事量・睡眠量・間食・ストレスを、1日1件の3段階評価で記録する（[ADR 0007](adr/0007-daily-lifestyle-record.md)）。
3. **CIの確認（未実施）**: GitHub Actionsで成功することを確認し、Phase 2を完了とする。

## 着手前に必要な判断

- **Phase 3**: 認証方式（Identity Platformなど）。
- **Phase 6**: Google Cloudの予算上限と予算アラート。Cloud SQLは使っていない間も課金されます。
- **Phase 7**: Vertex AIへ送る健康関連データの範囲と、ユーザーの同意。
