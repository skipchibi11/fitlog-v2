const timeoutMs = 10_000;

const messages: Record<string, string> = {
  invalid_weight: '体重は20〜300kgの範囲で、小数第1位までで入力してください。',
  invalid_measured_at: '測定日時には、現在までの日時を入力してください。',
  invalid_lifestyle: 'すべての項目を選択してください。',
  invalid_date: '日付には、今日までの日付を入力してください。',
};

/** 画面にそのまま表示できるメッセージを持つエラー */
export class ApiError extends Error {
  readonly status: number | undefined;

  constructor(message: string, status?: number) {
    super(message);
    this.status = status;
  }
}

export const messageOf = (error: unknown) =>
  error instanceof ApiError ? error.message : '予期しないエラーが発生しました。';

/** fallback は、原因を利用者が直せないときに表示するメッセージ */
export async function request(path: string, fallback: string, init?: RequestInit): Promise<Response> {
  let response: Response;
  try {
    response = await fetch(`/api/record${path}`, { ...init, signal: AbortSignal.timeout(timeoutMs) });
  } catch {
    throw new ApiError(fallback);
  }
  if (!response.ok) {
    const body = (await response.json().catch(() => null)) as { code?: string } | null;
    throw new ApiError(messages[body?.code ?? ''] ?? fallback, response.status);
  }
  return response;
}

export const jsonBody = (method: 'POST' | 'PUT', body: unknown): RequestInit => ({
  method,
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify(body),
});
