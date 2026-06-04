import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  ClmDashboard,
  ComplianceCheck,
  ComplianceCheckInput,
  ContractClause,
  ContractDocument,
  ContractGuarantee,
  ContractLifecycleRequest,
  ContractObligation,
  ContractTemplate,
  CreateContractGuaranteeInput,
  CreateContractLifecycleRequestInput,
  CreateContractObligationInput,
  GenerateContractDocumentInput,
} from '../types';

const CLM_QUERY_KEY = 'clm';

export function useClmDashboard() {
  return useQuery({
    queryKey: [CLM_QUERY_KEY, 'dashboard'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ClmDashboard>>('/clm/dashboard');
      return response.data.data;
    },
  });
}

export function useContractTemplates() {
  return useQuery({
    queryKey: [CLM_QUERY_KEY, 'templates'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ContractTemplate[]>>('/clm/templates');
      return response.data.data;
    },
  });
}

export function useContractClauses() {
  return useQuery({
    queryKey: [CLM_QUERY_KEY, 'clauses'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ContractClause[]>>('/clm/clauses');
      return response.data.data;
    },
  });
}

export function useContractLifecycleRequests() {
  return useQuery({
    queryKey: [CLM_QUERY_KEY, 'requests'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ContractLifecycleRequest[]>>('/clm/requests');
      return response.data.data;
    },
  });
}

export function useCreateContractLifecycleRequest() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: CreateContractLifecycleRequestInput) => {
      const payload: Record<string, unknown> = {
        award_reference: input.awardReference,
        vendor_id: input.vendorId,
        project_id: input.projectId,
        scope_summary: input.scopeSummary,
        estimated_value: input.estimatedValue,
      };
      if (input.rfqId) {
        payload.rfq_id = input.rfqId;
      }
      if (input.sourcingEventId) {
        payload.sourcing_event_id = input.sourcingEventId;
      }
      const response = await apiClient.post<ApiResponse<ContractLifecycleRequest>>('/clm/requests', payload);
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [CLM_QUERY_KEY] });
    },
  });
}

export function useContractDocuments(contractId: string) {
  return useQuery({
    queryKey: [CLM_QUERY_KEY, 'documents', contractId],
    enabled: !!contractId,
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ContractDocument[]>>(`/clm/contracts/${contractId}/documents`);
      return response.data.data;
    },
  });
}

export function useGenerateContractDocument(contractId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: GenerateContractDocumentInput) => {
      const payload: Record<string, unknown> = {
        template_id: input.templateId,
        title: input.title,
        document_type: input.documentType,
      };
      if (input.contractRequestId) {
        payload.contract_request_id = input.contractRequestId;
      }
      const response = await apiClient.post<ApiResponse<ContractDocument>>(`/clm/contracts/${contractId}/documents`, payload);
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [CLM_QUERY_KEY, 'documents', contractId] });
    },
  });
}

export function useContractObligations(contractId: string) {
  return useQuery({
    queryKey: [CLM_QUERY_KEY, 'obligations', contractId],
    enabled: !!contractId,
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ContractObligation[]>>(`/clm/contracts/${contractId}/obligations`);
      return response.data.data;
    },
  });
}

export function useCreateContractObligation(contractId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: CreateContractObligationInput) => {
      const payload: Record<string, unknown> = {
        obligation_type: input.obligationType,
        title: input.title,
        due_date: input.dueDate,
      };
      if (input.ownerUserId) {
        payload.owner_user_id = input.ownerUserId;
      }
      const response = await apiClient.post<ApiResponse<ContractObligation>>(`/clm/contracts/${contractId}/obligations`, payload);
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [CLM_QUERY_KEY, 'obligations', contractId] });
    },
  });
}

export function useCreateContractGuarantee(contractId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: CreateContractGuaranteeInput) => {
      const response = await apiClient.post<ApiResponse<ContractGuarantee>>(`/clm/contracts/${contractId}/guarantees`, {
        guarantee_type: input.guaranteeType,
        provider_name: input.providerName,
        reference_number: input.referenceNumber,
        amount: input.amount,
        expiry_date: input.expiryDate,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [CLM_QUERY_KEY] });
    },
  });
}

export function useCheckContractCompliance(contractId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: ComplianceCheckInput) => {
      const payload: Record<string, unknown> = {
        object_type: input.objectType,
        object_id: input.objectId,
      };
      if (input.vendorId) {
        payload.vendor_id = input.vendorId;
      }
      if (input.amount !== undefined) {
        payload.amount = input.amount;
      }
      if (input.checkDate) {
        payload.check_date = input.checkDate;
      }
      if (input.milestoneId) {
        payload.milestone_id = input.milestoneId;
      }
      const response = await apiClient.post<ApiResponse<ComplianceCheck>>(`/clm/contracts/${contractId}/compliance-check`, payload);
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [CLM_QUERY_KEY] });
    },
  });
}
