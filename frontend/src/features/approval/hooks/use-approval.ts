import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  ApprovalMatrix,
  ApprovalRequest,
  ConfigureMatrixRequest,
  SubmitApprovalRequest,
  ApproveRequest,
  RejectRequest,
  ReviseRequest,
  Delegate,
  CreateDelegateRequest,
} from '../types';

const APPROVAL_MATRIX_KEY = 'approval-matrix';
const PENDING_APPROVALS_KEY = 'pending-approvals';
const APPROVAL_HISTORY_KEY = 'approval-history';
const DELEGATES_KEY = 'delegates';
const PROJECTS_KEY = 'projects';
const PROJECT_BUDGET_OVERVIEW_KEY = 'project-budget-overview';

// --- Approval Matrix ---

export function useApprovalMatrix() {
  return useQuery({
    queryKey: [APPROVAL_MATRIX_KEY],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ApprovalMatrix[]>>('/approval-matrix');
      return response.data.data;
    },
  });
}

export function useConfigureMatrix() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: ConfigureMatrixRequest) => {
      const response = await apiClient.put<ApiResponse<ApprovalMatrix>>('/approval-matrix', {
        object_type: data.objectType,
        min_value: data.minValue,
        max_value: data.maxValue,
        risk_level: data.riskLevel,
        procurement_route: data.procurementRoute,
        project_id: data.projectId,
        is_active: data.isActive,
        steps: data.steps.map((s) => ({
          step_order: s.stepOrder,
          approver_role_id: s.approverRoleId,
          sla_hours: s.slaHours,
        })),
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [APPROVAL_MATRIX_KEY] });
    },
  });
}

// --- Submit for Approval ---

export function useSubmitForApproval() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: SubmitApprovalRequest) => {
      const response = await apiClient.post<ApiResponse<ApprovalRequest>>('/approvals/submit', {
        object_type: data.objectType,
        object_id: data.objectId,
        value: data.value,
        risk_level: data.riskLevel,
        procurement_route: data.procurementRoute,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PENDING_APPROVALS_KEY] });
      void queryClient.invalidateQueries({ queryKey: [PROJECTS_KEY] });
      void queryClient.invalidateQueries({ queryKey: [PROJECT_BUDGET_OVERVIEW_KEY] });
    },
  });
}

// --- Pending Approvals ---

export function usePendingApprovals() {
  return useQuery({
    queryKey: [PENDING_APPROVALS_KEY],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ApprovalRequest[]>>('/approvals/pending');
      return response.data.data;
    },
    refetchInterval: 60_000, // Refresh every minute for SLA countdown
  });
}

// --- Approval Actions ---

export function useApprove(requestId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: ApproveRequest) => {
      const response = await apiClient.post<ApiResponse<ApprovalRequest>>(
        `/approvals/${requestId}/approve`,
        {
          remarks: data.remarks,
          delegate_of: data.delegateOf,
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PENDING_APPROVALS_KEY] });
      void queryClient.invalidateQueries({ queryKey: [APPROVAL_HISTORY_KEY] });
      void queryClient.invalidateQueries({ queryKey: [PROJECTS_KEY] });
      void queryClient.invalidateQueries({ queryKey: [PROJECT_BUDGET_OVERVIEW_KEY] });
    },
  });
}

export function useReject(requestId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: RejectRequest) => {
      const response = await apiClient.post<ApiResponse<ApprovalRequest>>(
        `/approvals/${requestId}/reject`,
        { reason: data.reason },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PENDING_APPROVALS_KEY] });
      void queryClient.invalidateQueries({ queryKey: [APPROVAL_HISTORY_KEY] });
      void queryClient.invalidateQueries({ queryKey: [PROJECTS_KEY] });
      void queryClient.invalidateQueries({ queryKey: [PROJECT_BUDGET_OVERVIEW_KEY] });
    },
  });
}

export function useRevise(requestId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: ReviseRequest) => {
      const response = await apiClient.post<ApiResponse<ApprovalRequest>>(
        `/approvals/${requestId}/revise`,
        { comments: data.comments },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PENDING_APPROVALS_KEY] });
      void queryClient.invalidateQueries({ queryKey: [APPROVAL_HISTORY_KEY] });
      void queryClient.invalidateQueries({ queryKey: [PROJECTS_KEY] });
      void queryClient.invalidateQueries({ queryKey: [PROJECT_BUDGET_OVERVIEW_KEY] });
    },
  });
}

// --- Approval History ---

export function useApprovalHistory(objectId: string | undefined) {
  return useQuery({
    queryKey: [APPROVAL_HISTORY_KEY, objectId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ApprovalRequest[]>>(
        '/approvals/pending',
        { params: { object_id: objectId } },
      );
      return response.data.data;
    },
    enabled: !!objectId,
  });
}

// --- Delegates ---

export function useDelegates() {
  return useQuery({
    queryKey: [DELEGATES_KEY],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<Delegate[]>>('/approvals/delegates');
      return response.data.data;
    },
  });
}

export function useCreateDelegate() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateDelegateRequest) => {
      const response = await apiClient.post<ApiResponse<Delegate>>('/approvals/delegates', {
        delegate_user_id: data.delegateUserId,
        role_id: data.roleId,
        start_date: data.startDate,
        end_date: data.endDate,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [DELEGATES_KEY] });
    },
  });
}

export function useRemoveDelegate() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (delegateId: string) => {
      await apiClient.delete(`/approvals/delegates/${delegateId}`);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [DELEGATES_KEY] });
    },
  });
}
