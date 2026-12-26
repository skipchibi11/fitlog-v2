import { useEffect, useState } from 'react';
import { fetchHealth, services, type Health } from './health';
import { Lifestyles } from './Lifestyles';
import { Weights } from './Weights';

const labels: Record<Health, string> = {
  ready: '正常',
  'not-ready': '準備未完了（DB接続を確認してください）',
  unreachable: '応答なし',
};

function ServiceStatus({ name, path }: { name: string; path: string }) {
  const [health, setHealth] = useState<Health>();

  useEffect(() => {
    let active = true;
    void fetchHealth(path).then((result) => {
      if (active) setHealth(result);
    });
    return () => {
      active = false;
    };
  }, [path]);

  return (
    <li>
      <span>{name}</span>
      <strong className={health}>{health ? labels[health] : '確認中…'}</strong>
    </li>
  );
}

export function App() {
  return (
    <main>
      <h1>fitlog-v2</h1>
      <Weights />
      <Lifestyles />
      <h2>サービスの稼働状況</h2>
      <ul aria-label="サービスの稼働状況">
        {services.map((service) => (
          <ServiceStatus key={service.name} {...service} />
        ))}
      </ul>
    </main>
  );
}
