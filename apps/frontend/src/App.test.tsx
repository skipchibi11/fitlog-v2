import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, expect, test, vi } from 'vitest';
import { App } from './App';
import { fetchHealth } from './health';

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

test('サービスごとの状態を独立して表示する', async () => {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (path: string) => new Response(null, { status: path.includes('record') ? 200 : 503 })),
  );
  render(<App />);

  const [record, prediction] = within(
    screen.getByRole('list', { name: 'サービスの稼働状況' }),
  ).getAllByRole('listitem');
  await vi.waitFor(() => {
    expect(record?.textContent).toBe('record-service正常');
    expect(prediction?.textContent).toContain('準備未完了');
  });
});

test.each([
  [200, 'ready'],
  [503, 'not-ready'],
  [500, 'unreachable'],
])('HTTP %i を %s と判定する', async (status, expected) => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(null, { status })));
  expect(await fetchHealth('/x')).toBe(expected);
});

test('通信エラーを unreachable と判定する', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => Promise.reject(new TypeError('network'))));
  expect(await fetchHealth('/x')).toBe('unreachable');
});
