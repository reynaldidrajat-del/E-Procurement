import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse, PaginatedResponse, ListQueryParams } from '@/types';
import type {
  ProcurementPlan,
  ProcurementPackage,
  RoadmapItem,
  BudgetCheckResult,
  CreatePlanRequest,
  CreatePackageRequest,
  UpdatePackageRequest,
} from '../types';

const PLANS_QUERY_KEY = 'procurement-plans';

type RoadmapResponse = {
  packages: ProcurementPackage[];
};

type BudgetCheckApiResponse = Partial<BudgetCheckResult> & {
  totalEstimated?: number | undefined;
  status?: string | undefined;
};

function normalizePackage(pkg: ProcurementPackage): ProcurementPackage {
  const description = pkg.description ?? pkg.packageName ?? '';
  const estimatedValue = pkg.estimatedValue ?? pkg.estimatedBudget ?? 0;

  return {
    ...pkg,
    packageName: pkg.packageName ?? description,
    description,
    estimatedBudget: pkg.estimatedBudget ?? estimatedValue,
    estimatedValue,
    rfqLevel: pkg.rfqLevel ?? 0,
    plannedRfqDate: pkg.plannedRfqDate ?? '',
    plannedPoDate: pkg.plannedPoDate ?? '',
    plannedDeliveryDate: pkg.plannedDeliveryDate ?? '',
  };
}

function toRoadmapItem(pkg: ProcurementPackage): RoadmapItem {
  const normalized = normalizePackage(pkg);
  const plannedPo = new Date(normalized.plannedPoDate);
  const plannedDelivery = new Date(normalized.plannedDeliveryDate);
  const leadMs = plannedDelivery.getTime() - plannedPo.getTime();
  const deliveryLeadDays = Number.isNaN(leadMs) ? 0 : Math.max(Math.ceil(leadMs / 86_400_000), 0);

  return {
    packageId: normalized.id,
    packageCode: normalized.packageCode,
    packageName: normalized.packageName,
    procurementRoute: normalized.procurementRoute,
    riskLevel: normalized.riskLevel,
    estimatedBudget: normalized.estimatedBudget,
    plannedRfqDate: normalized.plannedRfqDate,
    plannedPoDate: normalized.plannedPoDate,
    plannedDeliveryDate: normalized.plannedDeliveryDate,
    isLongLead: normalized.isLongLead,
    deliveryLeadDays,
  };
}

export function useProcurementPlans(params?: ListQueryParams) {
  return useQuery({
    queryKey: [PLANS_QUERY_KEY, params],
    queryFn: async () => {
      const response = await apiClient.get<PaginatedResponse<ProcurementPlan>>(
        '/procurement-plans',
        { params },
      );
      return response.data;
    },
  });
}

export function useProcurementPlan(id: string) {
  return useQuery({
    queryKey: [PLANS_QUERY_KEY, id],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ProcurementPlan>>(
        `/procurement-plans/${id}`,
      );
      return response.data.data;
    },
    enabled: !!id,
  });
}

export function usePlanPackages(planId: string) {
  return useQuery({
    queryKey: [PLANS_QUERY_KEY, planId, 'packages'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ProcurementPackage[]>>(
        `/procurement-plans/${planId}/packages`,
      );
      return response.data.data.map(normalizePackage);
    },
    enabled: !!planId,
  });
}

export function usePlanRoadmap(planId: string) {
  return useQuery({
    queryKey: [PLANS_QUERY_KEY, planId, 'roadmap'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<RoadmapResponse>>(
        `/procurement-plans/${planId}/roadmap`,
      );
      return response.data.data.packages.map(toRoadmapItem);
    },
    enabled: !!planId,
  });
}

export function useBudgetCheck(planId: string) {
  return useQuery({
    queryKey: [PLANS_QUERY_KEY, planId, 'budget-check'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<BudgetCheckApiResponse>>(
        `/procurement-plans/${planId}/budget-check`,
      );
      const data = response.data.data;
      const totalEstimatedBudget = data.totalEstimatedBudget ?? data.totalEstimated ?? 0;
      const availableBudget = data.availableBudget ?? 0;
      const overrunAmount = data.overrunAmount ?? Math.max(totalEstimatedBudget - availableBudget, 0);

      return {
        status: data.status === 'overrun' ? 'overrun' : 'within_budget',
        totalEstimatedBudget,
        availableBudget,
        overrunAmount,
        isOverrun: data.isOverrun ?? overrunAmount > 0,
      } satisfies BudgetCheckResult;
    },
    enabled: !!planId,
  });
}

export function useCreatePlan() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreatePlanRequest) => {
      const response = await apiClient.post<ApiResponse<ProcurementPlan>>(
        '/procurement-plans',
        {
          project_id: data.projectId,
          plan_name: data.planName,
          fiscal_year: data.fiscalYear,
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PLANS_QUERY_KEY] });
    },
  });
}

export function useAddPackage(planId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreatePackageRequest) => {
      const response = await apiClient.post<ApiResponse<ProcurementPackage>>(
        `/procurement-plans/${planId}/packages`,
        {
          description: data.packageName,
          wbs_id: data.wbsId,
          cost_code_id: data.costCodeId,
          estimated_value: data.estimatedBudget,
          procurement_route: data.procurementRoute,
          rfq_level: data.rfqLevel,
          risk_level: data.riskLevel,
          planned_rfq_date: data.plannedRfqDate,
          planned_po_date: data.plannedPoDate,
          planned_delivery_date: data.plannedDeliveryDate,
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PLANS_QUERY_KEY, planId] });
    },
  });
}

export function useUpdatePackage(planId: string, packageId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: UpdatePackageRequest) => {
      const response = await apiClient.put<ApiResponse<ProcurementPackage>>(
        `/procurement-plans/${planId}/packages/${packageId}`,
        {
          description: data.packageName,
          wbs_id: data.wbsId,
          cost_code_id: data.costCodeId,
          estimated_value: data.estimatedBudget,
          procurement_route: data.procurementRoute,
          rfq_level: data.rfqLevel,
          risk_level: data.riskLevel,
          planned_rfq_date: data.plannedRfqDate,
          planned_po_date: data.plannedPoDate,
          planned_delivery_date: data.plannedDeliveryDate,
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PLANS_QUERY_KEY, planId] });
    },
  });
}

export function useApprovePlan(planId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async () => {
      const response = await apiClient.post<ApiResponse<ProcurementPlan>>(
        `/procurement-plans/${planId}/approve`,
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PLANS_QUERY_KEY] });
    },
  });
}
