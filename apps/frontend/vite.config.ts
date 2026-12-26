import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

// gateway の実装までは、開発サーバーが各サービスへ中継する（docs/adr/0004）
const proxyTo = (prefix: string, target: string) => ({
  [prefix]: { target, rewrite: (path: string) => path.slice(prefix.length) },
});

export default defineConfig({
  plugins: [react()],
  server: {
    host: '0.0.0.0',
    port: 5173,
    strictPort: true,
    proxy: {
      ...proxyTo('/api/record', process.env.RECORD_SERVICE_URL ?? 'http://localhost:8081'),
      ...proxyTo('/api/prediction', process.env.PREDICTION_SERVICE_URL ?? 'http://localhost:8082'),
    },
  },
  test: { environment: 'jsdom' },
});
