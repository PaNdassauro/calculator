import type {
  ApiErrorResponse,
  CalculateRequest,
  CalculateResponse,
} from '../types/calculator';

const DEFAULT_ERROR_MESSAGE =
  'ERROR: The calculation could not be completed. Please try again.';
const UNREACHABLE_SERVER_ERROR_MESSAGE =
  'ERROR: Unable to reach the calculator server. Please make sure the backend is running and try again.';

/**
 * Ensures any client or API error message is consistently formatted with an `ERROR: ` prefix.
 */
export function formatErrorMessage(message: string): string {
  const trimmed = message.trim();
  if (trimmed.length === 0) {
    return DEFAULT_ERROR_MESSAGE;
  }
  if (/^error:\s*/i.test(trimmed)) {
    const body = trimmed.replace(/^error:\s*/i, '').trim();
    return body.length > 0 ? `ERROR: ${body}` : DEFAULT_ERROR_MESSAGE;
  }
  return `ERROR: ${trimmed}`;
}

/**
 * Returns a friendly `ERROR: ...` message when an HTTP error response has no JSON body.
 */
export function getHttpFallbackErrorMessage(status: number): string {
  switch (status) {
    case 502:
    case 503:
    case 504:
      return 'ERROR: Calculator server is temporarily unavailable. Please make sure the backend is running and try again.';
    case 500:
      return 'ERROR: Could not reach the calculator server. Please make sure the backend is running and try again.';
    case 408:
      return 'ERROR: The request timed out. Please try again.';
    default:
      return 'ERROR: The calculation request failed. Please try again.';
  }
}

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
 * Throws an `Error` with a friendly `ERROR: ...` message if the request or network fails.
 */
export async function calculate(request: CalculateRequest): Promise<number> {
  const baseUrl = getApiBaseUrl();

  let response: Response;
  try {
    response = await fetch(`${baseUrl}/api/calculate`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(request),
    });
  } catch {
    throw new Error(UNREACHABLE_SERVER_ERROR_MESSAGE);
  }

  let data: CalculateResponse | ApiErrorResponse | null = null;
  try {
    data = (await response.json()) as CalculateResponse | ApiErrorResponse;
  } catch {
    data = null;
  }

  if (!response.ok) {
    const message =
      data && 'error' in data && typeof data.error === 'string' && data.error.trim().length > 0
        ? formatErrorMessage(data.error)
        : getHttpFallbackErrorMessage(response.status);
    throw new Error(message);
  }

  if (!data || !('result' in data) || typeof data.result !== 'number') {
    throw new Error('ERROR: Received an unexpected response from the calculator server.');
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
