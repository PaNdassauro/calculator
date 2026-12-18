import type {
  ApiErrorResponse,
  CalculateRequest,
  CalculateResponse,
} from '../types/calculator';

/**
 * Returns the normalized API base URL from `VITE_API_URL`,
 * or an empty string to use relative `/api/...` paths.
 */
export function getApiBaseUrl(): string {
  const raw = import.meta.env.VITE_API_URL;
  if (typeof raw !== 'string') {
    return '';
  }
  return raw.trim().replace(/\/+$/, '');
}

/**
 * Sends a calculation request to `POST /api/calculate` and returns the numeric result.
 * Throws an `Error` with the backend error message if the request fails.
 */
export async function calculate(request: CalculateRequest): Promise<number> {
  const baseUrl = getApiBaseUrl();
  const response = await fetch(`${baseUrl}/api/calculate`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(request),
  });

  let data: CalculateResponse | ApiErrorResponse | null = null;
  try {
    data = (await response.json()) as CalculateResponse | ApiErrorResponse;
  } catch {
    data = null;
  }

  if (!response.ok) {
    const message =
      data && 'error' in data && typeof data.error === 'string' && data.error.length > 0
        ? data.error
        : 'Calculation failed';
    throw new Error(message);
  }

  if (!data || !('result' in data) || typeof data.result !== 'number') {
    throw new Error('Invalid response from server');
  }

  return data.result;
}

/**
 * Checks backend availability via `GET /api/health`.
 * Returns `true` when the server responds with `{ "status": "ok" }`, `false` otherwise.
 */
export async function checkHealth(): Promise<boolean> {
  try {
    const baseUrl = getApiBaseUrl();
    const response = await fetch(`${baseUrl}/api/health`);
    if (!response.ok) {
      return false;
    }
    const data = (await response.json()) as { status?: unknown };
    return data?.status === 'ok';
  } catch {
    return false;
  }
}
