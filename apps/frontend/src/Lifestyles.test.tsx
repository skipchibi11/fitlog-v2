import { cleanup, fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, expect, test, vi } from 'vitest';
import { Lifestyles } from './Lifestyles';

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const json = (status: number, body: unknown) => new Response(JSON.stringify(body), { status });
const choose = (group: string, option: string) =>
  fireEvent.click(within(screen.getByRole('group', { name: group })).getByLabelText(option));
const setDate = (value: string) => fireEvent.change(screen.getByLabelText('日付'), { target: { value } });

/** 日付ごとに1件だけ保持する、record-serviceの代役 */
function stubServer(records: Record<string, object>) {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (path: string, init?: RequestInit) => {
      const date = path.split('/lifestyles/')[1];
      if (!date) return json(200, { items: Object.values(records) });
      if (init?.method === 'PUT') records[date] = { date, ...(JSON.parse(String(init.body)) as object) };
      return records[date] ? json(200, records[date]) : json(404, { code: 'not_found' });
    }),
  );
}

test('新しい日の生活習慣を記録する', async () => {
  const records: Record<string, object> = {};
  stubServer(records);
  render(<Lifestyles />);
  setDate('2026-01-01');
  await vi.waitFor(() => expect(screen.getByRole('button', { name: '生活習慣を保存' })).toHaveProperty('disabled', false));

  choose('運動量', '少ない');
  choose('食事量', '普通');
  choose('睡眠量', '多め');
  choose('間食', 'なし');
  choose('ストレス', '高い');
  fireEvent.click(screen.getByRole('button', { name: '生活習慣を保存' }));

  expect(await screen.findByText(/運動量: 少ない \/ 食事量: 普通 \/ 睡眠量: 多め \/ 間食: なし \/ ストレス: 高い/)).toBeTruthy();
  expect(records).toEqual({
    '2026-01-01': { date: '2026-01-01', exercise: 'low', meal: 'normal', sleep: 'high', snack: 'none', stress: 'high' },
  });
});

test('履歴から選んだ日の内容を読み込み、修正する', async () => {
  const original = { date: '2026-01-01', exercise: 'low', meal: 'low', sleep: 'low', snack: 'high', stress: 'low' };
  const records: Record<string, object> = { '2026-01-01': original };
  stubServer(records);
  render(<Lifestyles />);
  fireEvent.click(await screen.findByRole('button', { name: '2026-01-01を修正' }));
  const save = await screen.findByRole('button', { name: '修正を保存' });

  choose('間食', 'なし');
  fireEvent.click(save);

  expect(await screen.findByRole('status')).toBeTruthy();
  expect(records).toEqual({ '2026-01-01': { ...original, snack: 'none' } });
});

test('登録済みの内容を確認できない間は保存させない', async () => {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (path: string) => (path.endsWith('/lifestyles') ? json(200, { items: [] }) : json(500, {}))),
  );
  render(<Lifestyles />);
  expect((await screen.findByRole('alert')).textContent).toBe('この日の記録を確認できませんでした。');
  expect(screen.getByRole('button', { name: '生活習慣を保存' })).toHaveProperty('disabled', true);
});
