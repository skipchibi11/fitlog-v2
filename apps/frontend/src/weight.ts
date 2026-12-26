import { jsonBody, request } from './api';

export type WeightRecord = { id: string; weightKg: number; measuredAt: string };

export async function listWeights(): Promise<WeightRecord[]> {
  const response = await request('/weights', '体重の履歴を取得できませんでした。');
  return ((await response.json()) as { items: WeightRecord[] }).items;
}

export async function recordWeight(weightKg: number, measuredAt: Date): Promise<void> {
  await request(
    '/weights',
    '記録できませんでした。時間をおいて再度お試しください。',
    jsonBody('POST', { weightKg, measuredAt: measuredAt.toISOString() }),
  );
}
