import { ApiError, jsonBody, request } from './api';

const levels = { low: '少ない', normal: '普通', high: '多め' };

export const fields = [
  { key: 'exercise', label: '運動量', options: levels },
  { key: 'meal', label: '食事量', options: levels },
  { key: 'sleep', label: '睡眠量', options: levels },
  { key: 'snack', label: '間食', options: { none: 'なし', low: '少ない', high: '多め' } },
  { key: 'stress', label: 'ストレス', options: { low: '低い', normal: '普通', high: '高い' } },
] as const satisfies { key: string; label: string; options: Record<string, string> }[];

export type Lifestyle = Record<(typeof fields)[number]['key'], string>;
export type LifestyleRecord = Lifestyle & { date: string };

export async function listLifestyles(): Promise<LifestyleRecord[]> {
  const response = await request('/lifestyles', '生活習慣の履歴を取得できませんでした。');
  return ((await response.json()) as { items: LifestyleRecord[] }).items;
}

/** 記録がない日は undefined を返す */
export async function findLifestyle(date: string): Promise<LifestyleRecord | undefined> {
  try {
    const response = await request(`/lifestyles/${date}`, 'この日の記録を確認できませんでした。');
    return (await response.json()) as LifestyleRecord;
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) return undefined;
    throw error;
  }
}

export async function saveLifestyle(date: string, lifestyle: Partial<Lifestyle>): Promise<void> {
  await request(
    `/lifestyles/${date}`,
    '保存できませんでした。時間をおいて再度お試しください。',
    jsonBody('PUT', lifestyle),
  );
}

export function describe(record: LifestyleRecord): string {
  return fields
    .map(({ key, label, options }) => `${label}: ${(options as Record<string, string>)[record[key]] ?? '不明'}`)
    .join(' / ');
}
