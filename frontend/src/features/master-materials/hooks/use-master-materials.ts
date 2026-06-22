import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient, normalizeApiArray } from '@/lib/api';
import type { ApiResponse, PaginatedResponse } from '@/types';
import type {
  MasterMaterial,
  MasterMaterialListParams,
  MasterMaterialStats,
  SaveMasterMaterialRequest,
} from '../types';

const MASTER_MATERIALS_QUERY_KEY = 'master-materials';
const MASTER_MATERIALS_STATS_QUERY_KEY = 'master-materials-stats';

type MasterMaterialsResponse = Omit<PaginatedResponse<MasterMaterial>, 'data'> & {
  data: MasterMaterial[] | null;
};

function toPayload(data: SaveMasterMaterialRequest) {
  return {
    material_code: data.materialCode,
    category: data.category,
    subcategory: data.subcategory,
    material_name: data.materialName,
    specification: data.specification,
    unit: data.unit,
    reference_price: data.referencePrice,
    currency: data.currency,
    price_basis: data.priceBasis,
    default_procurement_route: data.defaultProcurementRoute,
    lead_time_days: data.leadTimeDays,
    criticality: data.criticality,
    is_active: data.isActive,
    notes: data.notes,
  };
}

function toQueryParams(params?: MasterMaterialListParams) {
  return {
    page: params?.page,
    per_page: params?.pageSize,
    search: params?.search,
    category: params?.category,
    subcategory: params?.subcategory,
    active: params?.active,
  };
}

export function useMasterMaterials(params?: MasterMaterialListParams) {
  return useQuery({
    queryKey: [MASTER_MATERIALS_QUERY_KEY, params],
    queryFn: async () => {
      const response = await apiClient.get<MasterMaterialsResponse>(
        '/master/materials',
        { params: toQueryParams(params) },
      );
      return {
        ...response.data,
        data: normalizeApiArray(response.data.data),
      };
    },
  });
}

export function useMasterMaterialStats() {
  return useQuery({
    queryKey: [MASTER_MATERIALS_STATS_QUERY_KEY],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<MasterMaterialStats>>(
        '/master/materials/stats',
      );
      return response.data.data;
    },
  });
}

export function useCreateMasterMaterial() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: SaveMasterMaterialRequest) => {
      const response = await apiClient.post<ApiResponse<MasterMaterial>>(
        '/master/materials',
        toPayload(data),
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [MASTER_MATERIALS_QUERY_KEY] });
      void queryClient.invalidateQueries({ queryKey: [MASTER_MATERIALS_STATS_QUERY_KEY] });
    },
  });
}

export function useUpdateMasterMaterial(materialId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: SaveMasterMaterialRequest) => {
      const response = await apiClient.put<ApiResponse<MasterMaterial>>(
        `/master/materials/${materialId}`,
        toPayload(data),
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [MASTER_MATERIALS_QUERY_KEY] });
      void queryClient.invalidateQueries({ queryKey: [MASTER_MATERIALS_STATS_QUERY_KEY] });
    },
  });
}
