import type { AxiosError } from 'axios';

interface ApiErrorBody {
  code?: string;
  message?: string;
  details?: Record<string, string>;
}

interface ApiErrorResponse {
  error?: ApiErrorBody;
  message?: string;
}

export interface NormalizedApiError {
  message: string;
  code?: string;
  details?: Record<string, string>;
  status?: number;
  requestId?: string;
}

export function normalizeApiError(error: unknown, fallbackMessage: string): NormalizedApiError {
  if (isAxiosError(error)) {
    const responseBody = error.response?.data as ApiErrorResponse | undefined;
    const requestId = error.response?.headers?.['x-request-id'];
    const normalized: NormalizedApiError = {
      message:
        responseBody?.error?.message ??
        responseBody?.message ??
        error.message ??
        fallbackMessage,
    };

    if (error.response?.status !== undefined) {
      normalized.status = error.response.status;
    }
    if (responseBody?.error?.code !== undefined) {
      normalized.code = responseBody.error.code;
    }
    if (responseBody?.error?.details !== undefined) {
      normalized.details = responseBody.error.details;
    }
    if (typeof requestId === 'string' && requestId.length > 0) {
      normalized.requestId = requestId;
    }

    return normalized;
  }

  if (error instanceof Error) {
    return { message: error.message || fallbackMessage };
  }

  return { message: fallbackMessage };
}

export function getApiErrorMessage(error: unknown, fallbackMessage: string): string {
  const normalized = normalizeApiError(error, fallbackMessage);
  if (normalized.requestId) {
    return `${normalized.message} (Request ID: ${normalized.requestId})`;
  }
  return normalized.message;
}

export function logFrontendError(error: unknown, context: string): void {
  const normalized = normalizeApiError(error, 'Unexpected application error');
  console.error('[FrontendError]', {
    context,
    message: normalized.message,
    code: normalized.code,
    status: normalized.status,
    requestId: normalized.requestId,
    details: normalized.details,
  });
}

export function isApiNotFoundError(error: unknown): boolean {
  return isAxiosError(error) && error.response?.status === 404;
}

function isAxiosError(error: unknown): error is AxiosError {
  return Boolean(error && typeof error === 'object' && 'isAxiosError' in error);
}
