import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse, PaginatedResponse, ListQueryParams } from '@/types';
import type { User, CreateUserRequest, UpdateUserRequest } from '../types';

const USERS_QUERY_KEY = 'users';

export function useUsers(params?: ListQueryParams) {
  return useQuery({
    queryKey: [USERS_QUERY_KEY, params],
    queryFn: async () => {
      const response = await apiClient.get<PaginatedResponse<User>>('/users', {
        params,
      });
      return response.data;
    },
  });
}

export function useUser(id: string) {
  return useQuery({
    queryKey: [USERS_QUERY_KEY, id],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<User>>(`/users/${id}`);
      return response.data.data;
    },
    enabled: !!id,
  });
}

export function useCreateUser() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateUserRequest) => {
      const response = await apiClient.post<ApiResponse<User>>('/users', {
        email: data.email,
        first_name: data.firstName,
        last_name: data.lastName,
        password: data.password,
        user_type: data.userType,
        vendor_id: data.vendorId,
        status: data.status,
        role_ids: data.roleIds,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [USERS_QUERY_KEY] });
    },
  });
}

export function useUpdateUser(id: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: UpdateUserRequest) => {
      const response = await apiClient.put<ApiResponse<User>>(`/users/${id}`, {
        email: data.email,
        first_name: data.firstName,
        last_name: data.lastName,
        status: data.status,
        role_ids: data.roleIds,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [USERS_QUERY_KEY] });
    },
  });
}

export function useUpdateUserStatus(id: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (status: string) => {
      const response = await apiClient.patch<ApiResponse<User>>(
        `/users/${id}/status`,
        { status },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [USERS_QUERY_KEY] });
    },
  });
}
