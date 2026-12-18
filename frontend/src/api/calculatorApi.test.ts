import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  calculate,
  checkHealth,
  formatErrorMessage,
  getApiBaseUrl,
  getHttpFallbackErrorMessage,
} from './calculatorApi';

describe('formatErrorMessage', () => {
  it('preserves existing ERROR: prefix and adds it when missing', () => {
    expect(formatErrorMessage('ERROR: Division by zero')).toBe(
      'ERROR: Division by zero'
    );
    expect(formatErrorMessage('error:Division by zero')).toBe(
      'ERROR: Division by zero'
    );
    expect(formatErrorMessage('Division by zero')).toBe(
      'ERROR: Division by zero'
    );
    expect(formatErrorMessage('   ')).toBe(
      'ERROR: The calculation could not be completed. Please try again.'
    );
  });
});

describe('getHttpFallbackErrorMessage', () => {
  it('maps HTTP gateway, server, timeout, and generic statuses to ERROR messages', () => {
    expect(getHttpFallbackErrorMessage(502)).toBe(
      'ERROR: Calculator server is temporarily unavailable. Please make sure the backend is running and try again.'
    );
    expect(getHttpFallbackErrorMessage(503)).toBe(
      'ERROR: Calculator server is temporarily unavailable. Please make sure the backend is running and try again.'
    );
    expect(getHttpFallbackErrorMessage(500)).toBe(
      'ERROR: Could not reach the calculator server. Please make sure the backend is running and try again.'
    );
    expect(getHttpFallbackErrorMessage(408)).toBe(
      'ERROR: The request timed out. Please try again.'
    );
    expect(getHttpFallbackErrorMessage(404)).toBe(
      'ERROR: The calculation request failed. Please try again.'
    );
  });
});

describe('getApiBaseUrl', () => {
  afterEach(() => {
    vi.unstubAllEnvs();
  });

  it('returns empty string when VITE_API_URL is unset or blank', () => {
    vi.stubEnv('VITE_API_URL', '');
    expect(getApiBaseUrl()).toBe('');

    vi.stubEnv('VITE_API_URL', '   ');
    expect(getApiBaseUrl()).toBe('');
  });

  it('trims whitespace and strips trailing slashes', () => {
    vi.stubEnv('VITE_API_URL', '  http://localhost:8080///  ');
    expect(getApiBaseUrl()).toBe('http://localhost:8080');
  });
});

describe('calculate', () => {
  const fetchMock = vi.fn();

  beforeEach(() => {
    vi.stubGlobal('fetch', fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.unstubAllEnvs();
    fetchMock.mockReset();
  });

  it('posts JSON payload and returns result on 200 OK', async () => {
    fetchMock.mockResolvedValueOnce(
      new Response(JSON.stringify({ result: 8 }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    );

    const result = await calculate({ operation: 'add', a: 5, b: 3 });

    expect(result).toBe(8);
    expect(fetchMock).toHaveBeenCalledWith('/api/calculate', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ operation: 'add', a: 5, b: 3 }),
    });
  });

  it('uses VITE_API_URL prefix when configured', async () => {
    vi.stubEnv('VITE_API_URL', 'https://calc.example.com/');
    fetchMock.mockResolvedValueOnce(
      new Response(JSON.stringify({ result: 3 }), { status: 200 })
    );

    const result = await calculate({ operation: 'sqrt', a: 9 });

    expect(result).toBe(3);
    expect(fetchMock).toHaveBeenCalledWith(
      'https://calc.example.com/api/calculate',
      expect.objectContaining({ method: 'POST' })
    );
  });

  it('translates network TypeError (Failed to fetch) into a friendly ERROR message', async () => {
    fetchMock.mockRejectedValueOnce(new TypeError('Failed to fetch'));

    await expect(
      calculate({ operation: 'add', a: 1, b: 2 })
    ).rejects.toThrow(
      'ERROR: Unable to reach the calculator server. Please make sure the backend is running and try again.'
    );
  });

  it('normalizes backend error message on 400/422 responses and keeps existing ERROR prefix', async () => {
    fetchMock.mockResolvedValueOnce(
      new Response(JSON.stringify({ error: 'Division by zero' }), {
        status: 400,
        headers: { 'Content-Type': 'application/json' },
      })
    );

    await expect(
      calculate({ operation: 'divide', a: 10, b: 0 })
    ).rejects.toThrow('ERROR: Division by zero');

    fetchMock.mockResolvedValueOnce(
      new Response(
        JSON.stringify({
          code: 'NON_REAL_RESULT',
          error:
            'ERROR: Result is not a real number (cannot raise a negative number to a fractional exponent).',
        }),
        { status: 422, headers: { 'Content-Type': 'application/json' } }
      )
    );

    await expect(
      calculate({ operation: 'exponent', a: -8, b: 0.5 })
    ).rejects.toThrow(
      'ERROR: Result is not a real number (cannot raise a negative number to a fractional exponent).'
    );
  });

  it('throws friendly fallback message when proxy/server returns 500 empty body or 502 Bad Gateway', async () => {
    fetchMock.mockResolvedValueOnce(new Response('', { status: 500 }));
    await expect(
      calculate({ operation: 'add', a: 1, b: 2 })
    ).rejects.toThrow(
      'ERROR: Could not reach the calculator server. Please make sure the backend is running and try again.'
    );

    fetchMock.mockResolvedValueOnce(new Response('Bad Gateway', { status: 502 }));
    await expect(
      calculate({ operation: 'add', a: 1, b: 2 })
    ).rejects.toThrow(
      'ERROR: Calculator server is temporarily unavailable. Please make sure the backend is running and try again.'
    );
  });

  it('throws friendly ERROR message when 200 OK payload lacks numeric result', async () => {
    fetchMock.mockResolvedValueOnce(
      new Response(JSON.stringify({ wrong: 'shape' }), { status: 200 })
    );

    await expect(
      calculate({ operation: 'add', a: 1, b: 2 })
    ).rejects.toThrow(
      'ERROR: Received an unexpected response from the calculator server.'
    );
  });
});

describe('checkHealth', () => {
  const fetchMock = vi.fn();

  beforeEach(() => {
    vi.stubGlobal('fetch', fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    fetchMock.mockReset();
  });

  it('returns true when health endpoint returns status ok', async () => {
    fetchMock.mockResolvedValueOnce(
      new Response(JSON.stringify({ status: 'ok' }), { status: 200 })
    );

    await expect(checkHealth()).resolves.toBe(true);
    expect(fetchMock).toHaveBeenCalledWith('/api/health');
  });

  it('returns false on non-ok response, unexpected payload, or network error', async () => {
    fetchMock.mockResolvedValueOnce(new Response('{}', { status: 503 }));
    await expect(checkHealth()).resolves.toBe(false);

    fetchMock.mockResolvedValueOnce(
      new Response(JSON.stringify({ status: 'degraded' }), { status: 200 })
    );
    await expect(checkHealth()).resolves.toBe(false);

    fetchMock.mockRejectedValueOnce(new Error('Network down'));
    await expect(checkHealth()).resolves.toBe(false);
  });
});
