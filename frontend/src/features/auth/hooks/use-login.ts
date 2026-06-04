import { useMutation } from '@tanstack/react-query';
import { useNavigate, useLocation } from 'react-router-dom';
import { useState } from 'react';
import { apiClient, setTokens } from '@/lib/api';
import { useAuth } from '@/providers/auth-provider';
import { getPostLoginRedirectPath } from '@/lib/auth/redirect';
import type { ApiResponse, AuthUser } from '@/types';
import type { LoginFormValues } from '../schemas/login-schema';

/** Raw backend login response (snake_case) */
interface BackendLoginResponse {
  access_token?: string;
  refresh_token?: string;
  expires_in?: number;
  token_type?: string;
    user?: {
      id: string;
      email: string;
      first_name: string;
      last_name: string;
      user_type: 'internal' | 'vendor';
      vendor_id?: string;
      roles: string[];
      permissions: string[];
    };
  mfa_required?: boolean;
  mfa_token?: string;
}

export function useLogin() {
  const navigate = useNavigate();
  const location = useLocation();
  const { setUser } = useAuth();
  const [mfaSessionToken, setMfaSessionToken] = useState<string | null>(null);
  const [requiresMfa, setRequiresMfa] = useState(false);

  const from = (location.state as { from?: { pathname: string } })?.from?.pathname;

  const loginMutation = useMutation({
    mutationFn: async (data: LoginFormValues) => {
      const response = await apiClient.post<ApiResponse<BackendLoginResponse>>(
        '/auth/login',
        data,
      );
      return response.data.data;
    },
    onSuccess: (data) => {
      if (data.mfa_required) {
        setRequiresMfa(true);
        setMfaSessionToken(data.mfa_token ?? null);
      } else if (data.access_token && data.refresh_token && data.user) {
        setTokens(data.access_token, data.refresh_token);
        const user: AuthUser = {
          id: data.user.id,
          email: data.user.email,
          firstName: data.user.first_name,
          lastName: data.user.last_name,
          userType: data.user.user_type,
          roles: data.user.roles ?? [],
          permissions: data.user.permissions ?? [],
        };
        if (data.user.vendor_id !== undefined) {
          user.vendorId = data.user.vendor_id;
        }
        setUser(user);
        navigate(getPostLoginRedirectPath(user, from), { replace: true });
      }
    },
  });

  return {
    login: loginMutation.mutate,
    isLoading: loginMutation.isPending,
    error: loginMutation.error,
    requiresMfa,
    mfaSessionToken,
    resetMfa: () => {
      setRequiresMfa(false);
      setMfaSessionToken(null);
    },
  };
}
