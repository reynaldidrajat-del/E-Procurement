import { MutationCache, QueryCache, QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { type ReactNode, useMemo } from 'react';
import { clearTokens, logFrontendError } from '@/lib/api';

interface QueryProviderProps {
  children: ReactNode;
}

/**
 * TanStack Query provider with auth-aware error handling.
 * Automatically handles 401 responses by clearing tokens and redirecting to login.
 * Integrates with the API client's token refresh interceptor.
 */
export function QueryProvider({ children }: QueryProviderProps) {
  const queryClient = useMemo(
    () =>
      new QueryClient({
        queryCache: new QueryCache({
          onError: (error, query) => {
            logFrontendError(error, `query:${query.queryHash}`);
          },
        }),
        mutationCache: new MutationCache({
          onError: (error, _variables, _context, mutation) => {
            logFrontendError(error, `mutation:${mutation.options.mutationKey?.join(':') ?? 'anonymous'}`);
          },
        }),
        defaultOptions: {
          queries: {
            staleTime: 5 * 60 * 1000, // 5 minutes
            retry: (failureCount, error) => {
              // Don't retry on auth errors - the axios interceptor handles refresh
              if (isAuthError(error)) return false;
              // Don't retry on 4xx client errors (except 408 timeout)
              if (isClientError(error)) return false;
              // Retry up to 2 times for server errors
              return failureCount < 2;
            },
            refetchOnWindowFocus: false,
          },
          mutations: {
            retry: 0,
            onError: (error) => {
              // If a mutation gets a 401 after refresh attempt failed,
              // redirect to login. Credential failures should stay on the
              // form so the user can correct the email/password or MFA code.
              if (shouldRedirectForAuthError(error)) {
                clearTokens();
                redirectToLogin();
              }
            },
          },
        },
      }),
    [],
  );

  return (
    <QueryClientProvider client={queryClient}>
      {children}
    </QueryClientProvider>
  );
}

interface HttpErrorLike {
  response?: {
    status?: number;
  };
  config?: {
    url?: string;
  };
}

function getHttpError(error: unknown): HttpErrorLike | null {
  if (error && typeof error === 'object' && 'response' in error) {
    return error as HttpErrorLike;
  }
  return null;
}

/** Check if error is an authentication error (401) */
function isAuthError(error: unknown): boolean {
  return getHttpError(error)?.response?.status === 401;
}

function shouldRedirectForAuthError(error: unknown): boolean {
  return isAuthError(error) && !isCredentialAuthRequest(error);
}

function isCredentialAuthRequest(error: unknown): boolean {
  const url = getHttpError(error)?.config?.url;
  return url?.includes('/auth/login') === true || url?.includes('/auth/mfa/verify') === true;
}

function redirectToLogin(): void {
  if (window.location.pathname !== '/login') {
    window.location.assign('/login');
  }
}

/** Check if error is a client error (4xx, excluding 408 timeout) */
function isClientError(error: unknown): boolean {
  const status = getHttpError(error)?.response?.status;
  return status !== undefined && status >= 400 && status < 500 && status !== 408;
}
