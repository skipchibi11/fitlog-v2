export const services = [
  { name: 'record-service', path: '/api/record/health/ready' },
  { name: 'prediction-service', path: '/api/prediction/health/ready' },
] as const;

/** ready: 利用可能 / not-ready: 応答はあるが依存先が不調 / unreachable: 応答なし */
export type Health = 'ready' | 'not-ready' | 'unreachable';

export async function fetchHealth(path: string): Promise<Health> {
  try {
    const response = await fetch(path, { signal: AbortSignal.timeout(5000) });
    if (response.ok) return 'ready';
    return response.status === 503 ? 'not-ready' : 'unreachable';
  } catch {
    return 'unreachable';
  }
}
