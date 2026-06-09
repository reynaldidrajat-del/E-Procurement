import axios, { AxiosError, InternalAxiosRequestConfig } from 'axios';
import type { ApiResponse } from '@/types';

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? '/api/v1';

export const apiClient = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
  timeout: 30000,
});

interface AuthRetryRequestConfig extends InternalAxiosRequestConfig {
  _authRetry?: boolean;
}

function toCamelKey(key: string): string {
  return key.replace(/_([a-z])/g, (_, char: string) => char.toUpperCase());
}

function addCamelCaseAliases(value: unknown): unknown {
  if (Array.isArray(value)) {
    return value.map(addCamelCaseAliases);
  }

  if (value === null || typeof value !== 'object') {
    return value;
  }

  if (value instanceof Blob || value instanceof FormData || value instanceof Date) {
    return value;
  }

  const source = value as Record<string, unknown>;
  const output: Record<string, unknown> = { ...source };

  for (const [key, nestedValue] of Object.entries(source)) {
    const normalizedValue = addCamelCaseAliases(nestedValue);
    output[key] = normalizedValue;

    const camelKey = toCamelKey(key);
    if (camelKey !== key && output[camelKey] === undefined) {
      output[camelKey] = normalizedValue;
    }
  }

  return output;
}

function createRequestId(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID();
  }
  return `req-${Date.now()}-${Math.random().toString(16).slice(2)}`;
}

/** Get stored access token */
function getAccessToken(): string | null {
  return localStorage.getItem('access_token');
}

/** Get stored refresh token */
function getRefreshToken(): string | null {
  return localStorage.getItem('refresh_token');
}

/** Store tokens */
export function setTokens(accessToken: string, refreshToken: string): void {
  localStorage.setItem('access_token', accessToken);
  localStorage.setItem('refresh_token', refreshToken);
}

/** Clear tokens */
export function clearTokens(): void {
  localStorage.removeItem('access_token');
  localStorage.removeItem('refresh_token');
}

/** Check if user has stored tokens */
export function hasStoredTokens(): boolean {
  return getAccessToken() !== null;
}

// Request interceptor: attach JWT token
apiClient.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = getAccessToken();
    if (token && config.headers) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    if (config.headers && !config.headers['X-Request-ID']) {
      config.headers['X-Request-ID'] = createRequestId();
    }
    return config;
  },
  (error: AxiosError) => Promise.reject(error),
);

// Response interceptor: handle 401 and token refresh
let isRefreshing = false;
let failedQueue: Array<{
  resolve: (value: unknown) => void;
  reject: (reason: unknown) => void;
}> = [];

function processQueue(error: unknown, token: string | null = null): void {
  failedQueue.forEach(({ resolve, reject }) => {
    if (error) {
      reject(error);
    } else {
      resolve(token);
    }
  });
  failedQueue = [];
}

function isRefreshEndpoint(url: string | undefined): boolean {
  return url?.includes('/auth/refresh') ?? false;
}

function isCredentialAuthEndpoint(url: string | undefined): boolean {
  return url?.includes('/auth/login') === true || url?.includes('/auth/mfa/verify') === true;
}

function redirectToLogin(): void {
  if (window.location.pathname !== '/login') {
    window.location.href = '/login';
  }
}

apiClient.interceptors.response.use(
  (response) => {
    const body = response.data as
      | { meta?: { page?: number; per_page?: number; total?: number; total_pages?: number }; pagination?: unknown }
      | undefined;

    if (body && 'data' in body) {
      (body as { data?: unknown }).data = addCamelCaseAliases((body as { data?: unknown }).data);
    }

    if (body?.meta && body.pagination === undefined) {
      const page = body.meta.page ?? 1;
      const pageSize = body.meta.per_page ?? 20;
      const totalItems = body.meta.total ?? 0;
      const totalPages = body.meta.total_pages ?? 1;

      body.pagination = {
        page,
        pageSize,
        totalItems,
        totalPages,
        hasNext: page < totalPages,
        hasPrevious: page > 1,
      };
    }

    return response;
  },
  async (error: AxiosError<ApiResponse<unknown>>) => {
    const originalRequest = error.config as AuthRetryRequestConfig | undefined;

    if (!originalRequest || error.response?.status !== 401) {
      return Promise.reject(error);
    }

    if (isCredentialAuthEndpoint(originalRequest.url)) {
      return Promise.reject(error);
    }

    if (isRefreshEndpoint(originalRequest.url) || originalRequest._authRetry) {
      clearTokens();
      redirectToLogin();
      return Promise.reject(error);
    }

    originalRequest._authRetry = true;

    if (isRefreshing) {
      return new Promise((resolve, reject) => {
        failedQueue.push({ resolve, reject });
      }).then((token) => {
        if (originalRequest.headers) {
          originalRequest.headers.Authorization = `Bearer ${token as string}`;
        }
        return apiClient(originalRequest);
      });
    }

    isRefreshing = true;

    try {
      const refreshToken = getRefreshToken();
      if (!refreshToken) {
        throw new Error('No refresh token available');
      }

      const response = await axios.post<
        ApiResponse<{ access_token: string; refresh_token: string }>
      >(
        `${API_BASE_URL}/auth/refresh`,
        { refresh_token: refreshToken },
      );

      const { access_token: newAccessToken, refresh_token: newRefreshToken } = response.data.data;
      setTokens(newAccessToken, newRefreshToken);

      processQueue(null, newAccessToken);

      if (originalRequest.headers) {
        originalRequest.headers.Authorization = `Bearer ${newAccessToken}`;
      }
      return apiClient(originalRequest);
    } catch (refreshError) {
      processQueue(refreshError, null);
      clearTokens();
      redirectToLogin();
      return Promise.reject(refreshError);
    } finally {
      isRefreshing = false;
    }
  },
);
