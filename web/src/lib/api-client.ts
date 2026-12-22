import { ApiError } from './api-error';

/** Every API route answers with this envelope, success or failure. */
export type ApiEnvelope<T> = {
  success: boolean;
  time: string;
  total?: number;
  data: T;
  message?: string;
  errors?: Record<string, string>;
};

type QueryScalar = string | number | boolean | null | undefined;
type QueryParams = Record<string, QueryScalar | QueryScalar[]>;

const BASE_URL = import.meta.env.VITE_API_URL ?? '/api/v1';

let unauthorizedListener: (() => void) | null = null;
let unauthorizedNotified = false;

function buildQuery(params?: QueryParams): string {
  if (!params) return '';

  const search = new URLSearchParams();
  for (const [key, raw] of Object.entries(params)) {
    if (raw === undefined || raw === null) continue;

    // Arrays travel as a comma-separated list, which is what the list endpoints parse.
    if (Array.isArray(raw)) {
      const values = raw
        .filter((value) => value !== undefined && value !== null && value !== '')
        .map(String);
      if (values.length > 0) search.set(key, values.join(','));
      continue;
    }

    if (raw === '') continue;
    search.set(key, String(raw));
  }

  const query = search.toString();
  return query ? `?${query}` : '';
}

async function parseEnvelope<T>(response: Response): Promise<ApiEnvelope<T>> {
  let envelope: Partial<ApiEnvelope<T>> | null = null;
  try {
    envelope = (await response.json()) as Partial<ApiEnvelope<T>>;
  } catch {
    envelope = null;
  }

  if (response.ok && envelope?.success !== false) {
    // A success means the session is usable again, so the next 401 may notify once more.
    unauthorizedNotified = false;
    return {
      success: true,
      time: envelope?.time ?? '',
      total: envelope?.total,
      data: envelope?.data as T,
      message: envelope?.message,
      errors: envelope?.errors
    };
  }

  const message = envelope?.message ?? `permintaan gagal (${response.status})`;
  const fields = envelope?.errors;

  if (response.status === 401 && !unauthorizedNotified) {
    // Parallel queries often all 401 together; the shell only needs to hear it once.
    unauthorizedNotified = true;
    unauthorizedListener?.();
  }

  throw new ApiError(message || 'permintaan gagal', response.status, fields);
}

async function request<T>(
  method: 'GET' | 'POST' | 'PATCH' | 'PUT' | 'DELETE',
  path: string,
  options: { params?: QueryParams; body?: unknown } = {}
): Promise<ApiEnvelope<T>> {
  const url = `${BASE_URL}${path}${buildQuery(options.params)}`;
  const hasBody = options.body !== undefined;

  let response: Response;
  try {
    response = await fetch(url, {
      method,
      // The session cookie is HttpOnly, so every call has to opt into credentials.
      credentials: 'include',
      headers: hasBody ? { 'Content-Type': 'application/json' } : undefined,
      body: hasBody ? JSON.stringify(options.body) : undefined
    });
  } catch {
    throw new ApiError('tidak dapat menghubungi server', 0);
  }

  return parseEnvelope<T>(response);
}

export const apiClient = {
  get<T>(path: string, params?: QueryParams) {
    return request<T>('GET', path, { params });
  },
  post<T>(path: string, body?: unknown) {
    return request<T>('POST', path, { body });
  },
  /** Multipart writes leave Content-Type unset so fetch adds the boundary. */
  async postForm<T>(path: string, form: FormData): Promise<ApiEnvelope<T>> {
    let response: Response;
    try {
      response = await fetch(`${BASE_URL}${path}`, {
        method: 'POST',
        credentials: 'include',
        body: form
      });
    } catch {
      throw new ApiError('tidak dapat menghubungi server', 0);
    }
    return parseEnvelope<T>(response);
  },
  put<T>(path: string, body?: unknown) {
    return request<T>('PUT', path, { body });
  },
  patch<T>(path: string, body?: unknown) {
    return request<T>('PATCH', path, { body });
  },
  delete<T>(path: string, params?: QueryParams) {
    return request<T>('DELETE', path, { params });
  },
  /** Register the session-expired handler. Pass null to detach it. */
  onUnauthorized(listener: (() => void) | null) {
    unauthorizedListener = listener;
    unauthorizedNotified = false;
  }
};
