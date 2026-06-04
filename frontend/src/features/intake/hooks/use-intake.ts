import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import { requestOperation } from '@/lib/api/generated-client';
import type { ApiResponse } from '@/types';
import type {
  ConvertIntakeToPRRequest,
  ConvertIntakeToPRResponse,
  CreateIntakeRequest,
  IntakeDashboard,
  IntakeRequest,
  PolicyCheckRequest,
  PolicyResult,
  RecommendationsResponse,
  RequestTypeDefinition,
} from '../types';

const INTAKE_QUERY_KEY = 'intake-requests';

function toApiPayload(data: CreateIntakeRequest) {
  return {
    request_type: data.requestType,
    project_id: data.projectId || undefined,
    wbs_id: data.wbsId || undefined,
    cost_code_id: data.costCodeId || undefined,
    category: data.category || undefined,
    title: data.title,
    description: data.description || undefined,
    required_date: data.requiredDate || undefined,
    estimated_amount: data.estimatedAmount ?? 0,
    urgency: data.urgency ?? 'normal',
    answers: data.answers ?? {},
  };
}

function toConvertPayload(data: ConvertIntakeToPRRequest) {
  return {
    submit: data.submit ?? false,
    line_items: data.lineItems?.map((item) => ({
      item_code: item.itemCode || undefined,
      description: item.description,
      specification: item.specification || undefined,
      quantity: item.quantity,
      unit: item.unit,
      estimated_unit_price: item.estimatedUnitPrice,
    })),
  };
}

export function useIntakeRequestTypes() {
  return useQuery({
    queryKey: [INTAKE_QUERY_KEY, 'types'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<RequestTypeDefinition[]>>(
        '/intake-requests/types',
      );
      return response.data.data;
    },
  });
}

export function useIntakeDashboard() {
  return useQuery({
    queryKey: [INTAKE_QUERY_KEY, 'dashboard'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<IntakeDashboard>>(
        '/intake-requests/dashboard',
      );
      return response.data.data;
    },
  });
}

export function useIntakeRequests(params?: { status?: string; limit?: number; offset?: number }) {
  return useQuery({
    queryKey: [INTAKE_QUERY_KEY, params],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<IntakeRequest[]>>(
        '/intake-requests',
        { params },
      );
      return response.data.data;
    },
  });
}

export function usePolicyCheck() {
  return useMutation({
    mutationKey: [INTAKE_QUERY_KEY, 'policy-check'],
    mutationFn: async (data: PolicyCheckRequest) => {
      const response = await apiClient.post<ApiResponse<PolicyResult>>(
        '/intake-requests/policy-check',
        toApiPayload(data),
      );
      return response.data.data;
    },
  });
}

export function useCreateIntakeRequest() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationKey: [INTAKE_QUERY_KEY, 'create'],
    mutationFn: async (data: CreateIntakeRequest) => {
      const response = await apiClient.post<ApiResponse<IntakeRequest>>(
        '/intake-requests',
        toApiPayload(data),
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [INTAKE_QUERY_KEY] });
    },
  });
}

export function useConvertIntakeToPR() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationKey: [INTAKE_QUERY_KEY, 'convert-to-pr'],
    mutationFn: async ({ intakeId, ...data }: ConvertIntakeToPRRequest & { intakeId: string }) =>
      requestOperation<ConvertIntakeToPRResponse, ReturnType<typeof toConvertPayload>>(
        'convertIntakeToPurchaseRequest',
        {
          path: `/intake-requests/${intakeId}/convert-to-pr`,
          body: toConvertPayload(data),
        },
      ),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [INTAKE_QUERY_KEY] });
      void queryClient.invalidateQueries({ queryKey: ['purchase-requests'] });
    },
  });
}

export function useRecommendations(params: {
  requestType?: string | undefined;
  category?: string | undefined;
  query?: string | undefined;
  projectId?: string | undefined;
}) {
  const query = params.query?.trim() ?? '';
  const category = params.category?.trim() ?? '';

  return useQuery({
    queryKey: [INTAKE_QUERY_KEY, 'recommendations', params],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<RecommendationsResponse>>(
        '/intake-requests/recommendations',
        {
          params: {
            request_type: params.requestType,
            category,
            query,
            project_id: params.projectId,
            limit: 5,
          },
        },
      );
      return response.data.data;
    },
    enabled: query.length >= 2 || category.length >= 2,
  });
}
