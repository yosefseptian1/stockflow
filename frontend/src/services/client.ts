import type { ApiErrorDetail, ApiErrorEnvelope } from '../types/api';

export class ApiClientError extends Error {
  public readonly status: number;
  public readonly detail?: ApiErrorDetail;

  constructor(status: number, message: string, detail?: ApiErrorDetail) {
    super(message);
    this.name = 'ApiClientError';
    this.status = status;
    this.detail = detail;
  }
}

export async function apiRequest<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers ?? {}),
    },
  });

  const text = await response.text();
  let parsed: unknown = null;

  if (text) {
    try {
      parsed = JSON.parse(text);
    } catch {
      parsed = null;
    }
  }

  if (!response.ok) {
    const envelope = (parsed ?? {}) as ApiErrorEnvelope;
    const message =
      envelope.message || `Request failed with status ${response.status}`;
    throw new ApiClientError(response.status, message, envelope.error);
  }

  return parsed as T;
}