# 境界づけられたコンテキスト

各コンテキストは、担当するデータの唯一の所有者です。他のコンテキストのデータは、APIかイベントで取得します。

| コンテキスト | 所有するデータ | 発行するイベント（予定） | 購読するイベント（予定） |
|---|---|---|---|
| user | ユーザー、プロフィール、目標体重 | UserRegistered | なし |
| record | 体重、食事、間食、運動の記録 | WeightRecorded、MealRecorded、ExerciseRecorded | なし |
| prediction | 学習済みモデル、予測結果 | PredictionCompleted | WeightRecorded、MealRecorded、ExerciseRecorded |
| analytics | 分析用データ、分析結果 | なし | 全イベント |
| advice | 生成したアドバイス | なし | PredictionCompleted |
| notification | 通知設定、通知履歴 | なし | UserRegistered、WeightRecorded、GoalAchieved |

## 未決事項

- **GoalAchievedの発行元**: 目標体重はuser、体重はrecordが所有するため、どちらが判定するかは未定です。目標管理の実装時に決め、ADRに記録します。
- **間食記録のイベント**: 指定のイベント一覧に間食はありません。MealRecordedに含めるか、独立させるかを間食機能の実装時に決めます。

## 用語

| 用語 | 意味 |
|---|---|
| 記録（Record） | ユーザーが入力した、ある日時の体重・食事・間食・運動の事実 |
| 目標（Goal） | ユーザーが目指す体重 |
| 予測（Prediction） | 特定のモデルバージョンが算出した体重増減の見込み |
| アドバイス（Advice） | 記録と予測をもとにAIが生成した提案。医療上の診断ではない |
