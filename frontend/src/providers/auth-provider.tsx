import { createContext, useContext, useState, useCallback, useEffect, type ReactNode } from 'react';
import type { AuthUser } from '@/types';
import { apiClient, clearTokens, hasStoredTokens, setTokens } from '@/lib/api';

interface BackendAuthUser {
  id: string;
  email: string;
  first_name: string;
  last_name: string;
  user_type: 'internal' | 'vendor';
  vendor_id?: string;
  roles?: string[];
  permissions?: string[];
}

interface BackendLoginResponse {
  access_token?: string;
  refresh_token?: string;
  user?: BackendAuthUser;
  mfa_required?: boolean;
}

function mapAuthUser(user: BackendAuthUser): AuthUser {
  const mapped: AuthUser = {
    id: user.id,
    email: user.email,
    firstName: user.first_name,
    lastName: user.last_name,
    userType: user.user_type,
    roles: user.roles ?? [],
    permissions: user.permissions ?? [],
  };
  if (user.vendor_id !== undefined) {
    mapped.vendorId = user.vendor_id;
  }
  return mapped;
}

interface AuthContextValue {
  user: AuthUser | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  login: (email: string, password: string) => Promise<{ requiresMfa: boolean }>;
  logout: () => Promise<void>;
  setUser: (user: AuthUser | null) => void;
}

const AuthContext = createContext<AuthContextValue | undefined>(undefined);

interface AuthProviderProps {
  children: ReactNode;
}

export function AuthProvider({ children }: AuthProviderProps) {
  const [user, setUser] = useState<AuthUser | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  const isAuthenticated = user !== null;

  // Check for existing session on mount
  useEffect(() => {
    async function checkAuth() {
      if (!hasStoredTokens()) {
        setIsLoading(false);
        return;
      }

      try {
        const response = await apiClient.get<{ success: boolean; data: BackendAuthUser }>('/auth/me');
        setUser(mapAuthUser(response.data.data));
      } catch {
        clearTokens();
        setUser(null);
      } finally {
        setIsLoading(false);
      }
    }

    void checkAuth();
  }, []);

  const login = useCallback(async (email: string, password: string) => {
    const response = await apiClient.post<{ success: boolean; data: BackendLoginResponse }>(
      '/auth/login',
      { email, password },
    );

    const { data } = response.data;

    if (!data.mfa_required && data.access_token && data.refresh_token && data.user) {
      setTokens(data.access_token, data.refresh_token);
      setUser(mapAuthUser(data.user));
    }

    return { requiresMfa: data.mfa_required ?? false };
  }, []);

  const logout = useCallback(async () => {
    try {
      await apiClient.post('/auth/logout');
    } finally {
      clearTokens();
      setUser(null);
    }
  }, []);

  return (
    <AuthContext.Provider value={{ user, isAuthenticated, isLoading, login, logout, setUser }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext);
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
}
