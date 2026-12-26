import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, expect, test, vi } from 'vitest';
import { Weights } from './Weights';

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const json = (status: number, body: unknown) => new Response(JSON.stringify(body), { status });

function submitWeight(value: string) {
  fireEvent.change(screen.getByLabelText('体重（kg）'), { target: { value } });
  fireEvent.change(screen.getByLabelText('測定日時'), { target: { value: '2026-01-01T07:30' } });
  fireEvent.click(screen.getByRole('button', { name: '記録する' }));
}

test('記録すると履歴に反映し、入力欄を空にする', async () => {
  const items: unknown[] = [];
  vi.stubGlobal(
    'fetch',
    vi.fn(async (_path: string, init?: RequestInit) => {
      if (init?.method !== 'POST') return json(200, { items });
      const record = { id: '1', ...(JSON.parse(String(init.body)) as object) };
      items.push(record);
      return json(201, record);
    }),
  );
  render(<Weights />);
  await screen.findByText('まだ記録がありません。');

  submitWeight('65');

  expect(await screen.findByText('65.0 kg')).toBeTruthy();
  expect(items).toEqual([
    { id: '1', weightKg: 65, measuredAt: new Date(2026, 0, 1, 7, 30).toISOString() },
  ]);
  expect(screen.getByLabelText<HTMLInputElement>('体重（kg）').value).toBe('');
});

test('登録に失敗したら理由を表示し、入力を残す', async () => {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (_path: string, init?: RequestInit) =>
      init?.method === 'POST' ? json(400, { code: 'invalid_measured_at' }) : json(200, { items: [] }),
    ),
  );
  render(<Weights />);
  submitWeight('65.4');

  expect((await screen.findByRole('alert')).textContent).toContain('現在までの日時');
  expect(screen.getByLabelText<HTMLInputElement>('体重（kg）').value).toBe('65.4');
});

test('履歴を取得できないことを表示する', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response('bad gateway', { status: 502 })));
  render(<Weights />);
  expect((await screen.findByRole('alert')).textContent).toBe('体重の履歴を取得できませんでした。');
});
