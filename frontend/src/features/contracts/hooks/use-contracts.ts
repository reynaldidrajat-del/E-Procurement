import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse, ListQueryParams } from '@/types';
import type {
  Contract,
  ContractMilestone,
  VariationOrder,
  ContractAuditTrailResponse,
  CreateContractRequest,
  CreateVORequest,
  RejectVORequest,
  ContractListFilters,
} from '../types';

const CONTRACTS_QUERY_KEY = 'contracts';

export function useContracts(params?: ListQueryParams & ContractListFilters) {
  return useQuery({
    queryKey: [CONTRACTS_QUERY_KEY, params],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<{ contracts: Contract[]; total: number }>>(
        '/contracts',
        { params },
      );
      return response.data;
    },
  });
}

export function useContract(id: string) {
  return useQuery({
    queryKey: [CONTRACTS_QUERY_KEY, id],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<Contract>>(
        `/contracts/${id}`,
      );
      return response.data.data;
    },
    enabled: !!id,
  });
}

export function useContractMilestones(contractId: string) {
  return useQuery({
    queryKey: [CONTRACTS_QUERY_KEY, contractId, 'milestones'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ContractMilestone[]>>(
        `/contracts/${contractId}/milestones`,
      );
      return response.data.data;
    },
    enabled: !!contractId,
  });
}

export function useVariationOrders(contractId: string) {
  return useQuery({
    queryKey: [CONTRACTS_QUERY_KEY, contractId, 'variations'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<VariationOrder[]>>(
        `/contracts/${contractId}/variations`,
      );
      return response.data.data;
    },
    enabled: !!contractId,
  });
}

export function useContractAuditTrail(contractId: string) {
  return useQuery({
    queryKey: [CONTRACTS_QUERY_KEY, contractId, 'audit-trail'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ContractAuditTrailResponse>>(
        `/contracts/${contractId}/audit-trail`,
      );
      return response.data.data;
    },
    enabled: !!contractId,
  });
}

export function useCreateContract() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateContractRequest) => {
      const response = await apiClient.post<ApiResponse<Contract>>(
        '/contracts',
        {
          title: data.title,
          vendor_id: data.vendorId,
          project_id: data.projectId,
          scope: data.scope,
          original_value: data.originalValue,
          contract_type: data.contractType,
          start_date: data.startDate,
          end_date: data.endDate,
          payment_terms: data.paymentTerms ?? '',
          retention_percentage: data.retentionPercentage ?? null,
          liquidated_damages_rate: data.liquidatedDamagesRate ?? null,
          defect_liability_days: data.defectLiabilityDays ?? null,
          insurance_requirements: data.insuranceRequirements ?? '',
          performance_bond_percentage: data.performanceBondPercentage ?? null,
          advance_payment_bond_percentage: data.advancePaymentBondPercentage ?? null,
          change_order_rules: data.changeOrderRules ?? '',
          termination_clause: data.terminationClause ?? '',
          milestones: (data.milestones ?? []).map((m) => ({
            description: m.description,
            due_date: m.dueDate,
            deliverable: m.deliverable ?? '',
          })),
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [CONTRACTS_QUERY_KEY] });
    },
  });
}

export function useCreateVariationOrder(contractId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateVORequest) => {
      const response = await apiClient.post<ApiResponse<VariationOrder>>(
        `/contracts/${contractId}/variations`,
        {
          reason: data.reason,
          scope_change: data.scopeChange,
          quantity_change: data.quantityChange ?? 0,
          price_change: data.priceChange,
          schedule_impact_days: data.scheduleImpactDays ?? null,
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [CONTRACTS_QUERY_KEY] });
    },
  });
}

export function useApproveVO(voId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async () => {
      const response = await apiClient.post<ApiResponse<VariationOrder>>(
        `/variations/${voId}/approve`,
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [CONTRACTS_QUERY_KEY] });
    },
  });
}

export function useRejectVO(voId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: RejectVORequest) => {
      const response = await apiClient.post<ApiResponse<VariationOrder>>(
        `/variations/${voId}/reject`,
        { reason: data.reason },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [CONTRACTS_QUERY_KEY] });
    },
  });
}
