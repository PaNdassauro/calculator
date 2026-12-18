import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { calculate, checkHealth, getApiBaseUrl } from './calculatorApi';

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

  it('throws backend error message on 400 Bad Request', async () => {
    fetchMock.mockResolvedValueOnce(
      new Response(JSON.stringify({ error: 'Division by zero' }), {
        status: 400,
        headers: { 'Content-Type': 'application/json' },
      })
    );

    await expect(
      calculate({ operation: 'divide', a: 10, b: 0 })
    ).rejects.toThrow('Division by zero');
  });

  it('throws fallback message when error body is invalid JSON', async () => {
    fetchMock.mockResolvedValueOnce(
      new Response('Bad Gateway', { status: 502 })
    );

    await expect(
      calculate({ operation: 'add', a: 1, b: 2 })
    ).rejects.toThrow('Calculation failed');
  });

  it('throws when 200 OK payload lacks numeric result', async () => {
    fetchMock.mockResolvedValueOnce(
      new Response(JSON.stringify({ wrong: 'shape' }), { status: 200 })
    );

    await expect(
      calculate({ operation: 'add', a: 1, b: 2 })
    ).rejects.toThrow('Invalid response from server');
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
