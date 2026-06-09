import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  listBOQLines,
  createBOQLine,
  updateBOQLine,
  deleteBOQLine,
  bulkImportBOQLines,
  getBOQAvailableForPR,
  type CreateBOQLineRequest,
  type UpdateBOQLineRequest,
  type BulkImportBOQRequest,
} from '../services/boq-api';

const BOQ_LINES_KEY = 'boq-lines';

export function useBOQLines(projectId: string, wbsId: string) {
  return useQuery({
    queryKey: [BOQ_LINES_KEY, projectId, wbsId],
    queryFn: () => listBOQLines(projectId, wbsId),
    enabled: !!projectId && !!wbsId,
  });
}

export function useCreateBOQLine(projectId: string, wbsId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateBOQLineRequest) =>
      createBOQLine(projectId, wbsId, data),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BOQ_LINES_KEY, projectId, wbsId] });
      void queryClient.invalidateQueries({ queryKey: ['wbs-allocations', projectId] });
    },
  });
}

export function useUpdateBOQLine(projectId: string, wbsId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ lineId, data }: { lineId: string; data: UpdateBOQLineRequest }) =>
      updateBOQLine(projectId, wbsId, lineId, data),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BOQ_LINES_KEY, projectId, wbsId] });
      void queryClient.invalidateQueries({ queryKey: ['wbs-allocations', projectId] });
    },
  });
}

export function useDeleteBOQLine(projectId: string, wbsId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (lineId: string) => deleteBOQLine(projectId, wbsId, lineId),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BOQ_LINES_KEY, projectId, wbsId] });
      void queryClient.invalidateQueries({ queryKey: ['wbs-allocations', projectId] });
    },
  });
}

export function useBulkImportBOQ(projectId: string, wbsId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: BulkImportBOQRequest) =>
      bulkImportBOQLines(projectId, wbsId, data),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BOQ_LINES_KEY, projectId, wbsId] });
      void queryClient.invalidateQueries({ queryKey: ['wbs-allocations', projectId] });
    },
  });
}

export function useBOQAvailableForPR(projectId: string, wbsId: string) {
  return useQuery({
    queryKey: [BOQ_LINES_KEY, 'available', projectId, wbsId],
    queryFn: () => getBOQAvailableForPR(projectId, wbsId),
    enabled: !!projectId && !!wbsId,
  });
}
