import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type { Role, Permission, CreateRoleRequest, UpdateRolePermissionsRequest } from '../types';

const ROLES_QUERY_KEY = 'roles';
const PERMISSIONS_QUERY_KEY = 'permissions';

export function useRoles() {
  return useQuery({
    queryKey: [ROLES_QUERY_KEY],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<Role[]>>('/roles');
      return response.data.data;
    },
  });
}

export function usePermissions() {
  return useQuery({
    queryKey: [PERMISSIONS_QUERY_KEY],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<Permission[]>>('/permissions');
      return response.data.data;
    },
  });
}

export function useCreateRole() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateRoleRequest) => {
      const response = await apiClient.post<ApiResponse<Role>>('/roles', {
        name: data.name,
        description: data.description,
        role_type: data.roleType,
        permission_ids: data.permissionIds,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [ROLES_QUERY_KEY] });
    },
  });
}

export function useUpdateRolePermissions(roleId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: UpdateRolePermissionsRequest) => {
      const response = await apiClient.put<ApiResponse<Role>>(
        `/roles/${roleId}/permissions`,
        { permission_ids: data.permissionIds },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [ROLES_QUERY_KEY] });
    },
  });
}
