export interface LoginApiResponse {
  user: {
    id: string;
    email: string;
    firstName: string;
    lastName: string;
    userType: 'internal' | 'vendor';
    vendorId?: string;
    roles: string[];
    permissions: string[];
  };
  tokens: {
    accessToken: string;
    refreshToken: string;
    expiresAt: number;
  };
  requiresMfa: boolean;
  mfaSessionToken?: string;
}

export interface MfaVerifyApiResponse {
  user: {
    id: string;
    email: string;
    firstName: string;
    lastName: string;
    userType: 'internal' | 'vendor';
    vendorId?: string;
    roles: string[];
    permissions: string[];
  };
  tokens: {
    accessToken: string;
    refreshToken: string;
    expiresAt: number;
  };
}
