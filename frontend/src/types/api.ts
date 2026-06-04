/** Standard API response wrapper */
export interface ApiResponse<T> {
  success: boolean;
  data: T;
  message?: string;
  errors?: ApiError[];
}

/** API error detail */
export interface ApiError {
  field?: string;
  code: string;
  message: string;
}

/** Paginated response with metadata */
export interface PaginatedResponse<T> {
  success: boolean;
  data: T[];
  pagination: PaginationMeta;
}

/** Pagination metadata */
export interface PaginationMeta {
  page: number;
  pageSize: number;
  totalItems: number;
  totalPages: number;
  hasNext: boolean;
  hasPrevious: boolean;
}

/** Cursor-based pagination metadata */
export interface CursorPaginationMeta {
  cursor: string | null;
  nextCursor: string | null;
  hasMore: boolean;
  limit: number;
}

/** Cursor-based paginated response */
export interface CursorPaginatedResponse<T> {
  success: boolean;
  data: T[];
  pagination: CursorPaginationMeta;
}

/** Sort direction */
export type SortDirection = 'asc' | 'desc';

/** Common query parameters for list endpoints */
export interface ListQueryParams {
  page?: number;
  pageSize?: number;
  search?: string;
  sortBy?: string;
  sortDirection?: SortDirection;
}

/** Base entity with common fields */
export interface BaseEntity {
  id: string;
  createdAt: string;
  updatedAt: string;
}

/** User session info */
export interface AuthUser {
  id: string;
  email: string;
  firstName: string;
  lastName: string;
  userType: 'internal' | 'vendor';
  vendorId?: string;
  roles: string[];
  permissions: string[];
}

/** JWT token pair */
export interface TokenPair {
  accessToken: string;
  refreshToken: string;
  expiresAt: number;
}

/** Login request */
export interface LoginRequest {
  email: string;
  password: string;
}

/** Login response */
export interface LoginResponse {
  user: AuthUser;
  tokens: TokenPair;
  requiresMfa: boolean;
}

/** MFA verification request */
export interface MfaVerifyRequest {
  code: string;
  sessionToken: string;
}
