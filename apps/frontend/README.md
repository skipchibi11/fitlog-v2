# frontend

React / TypeScript / Viteによる画面です。体重と生活習慣の記録と履歴、各サービスの稼働状況を表示します。

Node.js 24以上が必要です。手元のNode.jsが古い場合は、リポジトリのルートでDockerを使って検証できます。

```sh
docker build --target test apps/frontend
```

Node.js 24がある場合:

```sh
npm ci
npm run dev
npm run lint && npm run typecheck && npm test && npm run build
```

`/api/record`と`/api/prediction`は、開発サーバーが各サービスへ中継します。中継先は`RECORD_SERVICE_URL`と`PREDICTION_SERVICE_URL`で変更できます。

TypeScriptは、`typescript-eslint`が7系に対応するまで6.0系に固定しています。
