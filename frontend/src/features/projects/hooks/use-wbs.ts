import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient, normalizeApiArray } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type { WBSNode, CreateWBSRequest } from '../types';

const WBS_QUERY_KEY = 'wbs';

type WBSNodeResponse = Omit<WBSNode, 'children'> & {
  children?: WBSNodeResponse[] | null;
};

function normalizeWBSNode(node: WBSNodeResponse): WBSNode {
  const children = normalizeApiArray(node.children).map(normalizeWBSNode);

  return {
    ...node,
    children: children.length > 0 ? children : undefined,
  };
}

export function useWBSTree(projectId: string) {
  return useQuery({
    queryKey: [WBS_QUERY_KEY, projectId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<WBSNodeResponse[] | null>>(
        `/projects/${projectId}/wbs`,
      );
      return normalizeApiArray(response.data.data).map(normalizeWBSNode);
    },
    enabled: !!projectId,
  });
}

export function useCreateWBS(projectId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateWBSRequest) => {
      const response = await apiClient.post<ApiResponse<WBSNode>>(
        `/projects/${projectId}/wbs`,
        {
          parent_id: data.parentId ?? '',
          code: data.code,
          name: data.name,
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [WBS_QUERY_KEY, projectId] });
    },
  });
}
