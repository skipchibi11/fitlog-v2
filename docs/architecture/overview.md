# システム構成

## 現在の構成（ローカル環境）

```mermaid
flowchart LR
  browser["ブラウザ"]
  subgraph compose["Docker Compose"]
    frontend["frontend<br/>React / Vite<br/>:5173"]
    record["record-service<br/>Go<br/>:8081"]
    migrate["record-migrate<br/>起動前に1回実行"]
    prediction["prediction-service<br/>FastAPI<br/>:8082"]
    subgraph pg["PostgreSQL :5432"]
      recordDb[("record_db")]
      predictionDb[("prediction_db")]
    end
  end
  browser --> frontend
  frontend -->|"/api/record"| record
  frontend -->|"/api/prediction"| prediction
  record --> recordDb
  migrate -->|スキーマを適用| recordDb
  prediction --> predictionDb
```

`/api/*`はViteの開発サーバーが中継します。各サービスのDBユーザーは、自分のDBにしか接続できません。

## 目標構成（未実装）

```mermaid
flowchart TB
  browser["ブラウザ"] --> frontend["frontend"]
  frontend --> gateway["gateway"]

  subgraph run["Cloud Run（サービス間はIAM認証）"]
    gateway
    user["user-service"]
    record["record-service"]
    prediction["prediction-service"]
    analytics["analytics-service"]
    advice["advice-service"]
    notification["notification-service"]
  end

  gateway -->|REST| user
  gateway -->|REST| record
  gateway -->|REST| prediction
  gateway -->|REST| analytics
  gateway -->|REST| advice

  user & record & prediction -->|発行| pubsub{{"Pub/Sub"}}
  pubsub -->|購読| prediction
  pubsub -->|購読| analytics
  pubsub -->|購読| advice
  pubsub -->|購読| notification

  user & record & prediction --> sql[("Cloud SQL<br/>サービス別DB")]
  analytics --> bq[("BigQuery")]
  advice --> vertex["Vertex AI"]
```

advice-serviceとnotification-serviceのデータストアは、実装するPhaseで決めます。
