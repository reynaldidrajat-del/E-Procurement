import { useMutation } from '@tanstack/react-query';
import { useNavigate, useLocation } from 'react-router-dom';
import { apiClient, setTokens } from '@/lib/api';
import { useAuth } from '@/providers/auth-provider';
import type { ApiResponse } from '@/types';

interface MfaVerifyParams {
  code: string;
  sessionToken: string;
}

interface BackendMfaVerifyResponse {
  access_token: string;
  refresh_token: string;
  user: {
    id: string;
    email: string;
    first_name: string;
    last_name: string;
    user_type: 'internal' | 'vendor';
    vendor_id?: string;
    roles?: string[];
    permissions?: string[];
  };
}

export function useMfaVerify() {
  const navigate = useNavigate();
  const location = useLocation();
  const { setUser } = useAuth();

  const from = (location.state as { from?: { pathname: string } })?.from?.pathname ?? '/';

  const verifyMutation = useMutation({
    mutationFn: async ({ code, sessionToken }: MfaVerifyParams) => {
      const response = await apiClient.post<ApiResponse<BackendMfaVerifyResponse>>(
        '/auth/mfa/verify',
        { code, mfa_token: sessionToken },
      );
      return response.data.data;
    },
    onSuccess: (data) => {
      setTokens(data.access_token, data.refresh_token);
      const user = {
        id: data.user.id,
        email: data.user.email,
        firstName: data.user.first_name,
        lastName: data.user.last_name,
        userType: data.user.user_type,
        roles: data.user.roles ?? [],
        permissions: data.user.permissions ?? [],
      };
      setUser(data.user.vendor_id === undefined ? user : { ...user, vendorId: data.user.vendor_id });
      navigate(from, { replace: true });
    },
  });

  return {
    verify: verifyMutation.mutate,
    isLoading: verifyMutation.isPending,
    error: verifyMutation.error,
  };
}
