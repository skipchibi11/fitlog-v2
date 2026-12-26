# GitHub Actions

[ci.yaml](ci.yaml)が、プルリクエストと`main`へのpushで次を検証します。

- `test`: 各サービスのDockerfileの`test`ステージ（lint、型検査、テスト）
- `integration`: Composeでの起動、マイグレーション、Repositoryの結合テスト、記録と履歴のAPI
