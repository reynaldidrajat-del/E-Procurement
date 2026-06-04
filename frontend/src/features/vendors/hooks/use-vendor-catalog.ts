import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse, PaginatedResponse, ListQueryParams } from '@/types';
import type {
  CatalogMaterial,
  CatalogService,
  CatalogItem,
  CreateCatalogMaterialRequest,
  CreateCatalogServiceRequest,
  BulkUploadResult,
  CatalogListQueryParams,
  ApproveCatalogItemRequest,
  RejectCatalogItemRequest,
} from '../types';

const MATERIALS_QUERY_KEY = 'vendor-catalog-materials';
const SERVICES_QUERY_KEY = 'vendor-catalog-services';

interface BulkUploadApiResponse {
  totalRows?: number | undefined;
  importedRows?: number | undefined;
  skippedRows?: number | undefined;
  errors?: Array<{ row: number; field: string; reason?: string | undefined; message?: string | undefined }> | undefined;
}

// Materials
export function useVendorMaterials(vendorId: string, params?: ListQueryParams) {
  return useQuery({
    queryKey: [MATERIALS_QUERY_KEY, vendorId, params],
    queryFn: async () => {
      const response = await apiClient.get<PaginatedResponse<CatalogMaterial>>(
        `/vendors/${vendorId}/catalog/materials`,
        { params },
      );
      return response.data;
    },
    enabled: !!vendorId,
  });
}

export function useCreateMaterial(vendorId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateCatalogMaterialRequest) => {
      const response = await apiClient.post<ApiResponse<CatalogMaterial>>(
        `/vendors/${vendorId}/catalog/materials`,
        {
          category: data.category,
          subcategory: data.subcategory,
          name: data.name,
          brand: data.brand,
          specification: data.specification,
          unit: data.unit,
          indicative_price: data.indicativePrice != null ? String(data.indicativePrice) : undefined,
          currency: data.currency,
          price_validity_days: data.priceValidityDays,
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [MATERIALS_QUERY_KEY, vendorId] });
    },
  });
}

export function useBulkUploadMaterials(vendorId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (file: File) => {
      const formData = new FormData();
      formData.append('file', file);

      const response = await apiClient.post<ApiResponse<BulkUploadApiResponse>>(
        `/vendors/${vendorId}/catalog/materials/bulk`,
        formData,
        { headers: { 'Content-Type': 'multipart/form-data' } },
      );
      const result = response.data.data;
      return {
        totalRows: result.totalRows ?? 0,
        successCount: result.importedRows ?? 0,
        errorCount: result.skippedRows ?? result.errors?.length ?? 0,
        errors: result.errors?.map((error) => ({
          row: error.row,
          field: error.field,
          message: error.message ?? error.reason ?? 'Invalid row',
        })),
      } satisfies BulkUploadResult;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [MATERIALS_QUERY_KEY, vendorId] });
    },
  });
}

export function useDeleteMaterial(vendorId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (materialId: string) => {
      await apiClient.delete(`/vendors/${vendorId}/catalog/materials/${materialId}`);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [MATERIALS_QUERY_KEY, vendorId] });
    },
  });
}

// Services
export function useVendorServices(vendorId: string, params?: ListQueryParams) {
  return useQuery({
    queryKey: [SERVICES_QUERY_KEY, vendorId, params],
    queryFn: async () => {
      const response = await apiClient.get<PaginatedResponse<CatalogService>>(
        `/vendors/${vendorId}/catalog/services`,
        { params },
      );
      return response.data;
    },
    enabled: !!vendorId,
  });
}

export function useCreateService(vendorId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateCatalogServiceRequest) => {
      const response = await apiClient.post<ApiResponse<CatalogService>>(
        `/vendors/${vendorId}/catalog/services`,
        {
          category: data.category,
          service_name: data.serviceName,
          scope_description: data.scopeDescription,
          experience_years: data.experienceYears,
          manpower_capacity: data.manpowerCapacity,
          service_coverage_area: data.serviceCoverageArea,
          certifications: data.certifications,
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [SERVICES_QUERY_KEY, vendorId] });
    },
  });
}

export function useDeleteService(vendorId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (serviceId: string) => {
      await apiClient.delete(`/vendors/${vendorId}/catalog/services/${serviceId}`);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [SERVICES_QUERY_KEY, vendorId] });
    },
  });
}

// Catalog search (public)
export function useCatalogSearch(query: string, params?: ListQueryParams) {
  return useQuery({
    queryKey: ['catalog-search', query, params],
    queryFn: async () => {
      const response = await apiClient.get<PaginatedResponse<CatalogMaterial>>(
        '/catalog/search',
        { params: { ...params, search: query } },
      );
      return response.data;
    },
    enabled: query.length >= 2,
  });
}

// --- Internal Dashboard Catalog Hooks ---

const CATALOG_ITEMS_QUERY_KEY = 'catalog-items';

export function useCatalogItems(params?: CatalogListQueryParams) {
  return useQuery({
    queryKey: [CATALOG_ITEMS_QUERY_KEY, params],
    queryFn: async () => {
      const response = await apiClient.get<PaginatedResponse<CatalogItem>>('/catalog', {
        params,
      });
      return response.data;
    },
  });
}

export function useCatalogItem(itemId: string) {
  return useQuery({
    queryKey: [CATALOG_ITEMS_QUERY_KEY, itemId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<CatalogItem>>(`/catalog/${itemId}`);
      return response.data.data;
    },
    enabled: !!itemId,
  });
}

export function useApproveCatalogItem(itemId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: ApproveCatalogItemRequest) => {
      const response = await apiClient.patch<ApiResponse<CatalogItem>>(
        `/catalog/${itemId}/approve`,
        {
          unspsc_code: data.unspscCode,
          internal_category: data.internalCategory,
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [CATALOG_ITEMS_QUERY_KEY] });
    },
  });
}

export function useRejectCatalogItem(itemId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: RejectCatalogItemRequest) => {
      const response = await apiClient.patch<ApiResponse<CatalogItem>>(
        `/catalog/${itemId}/reject`,
        data,
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [CATALOG_ITEMS_QUERY_KEY] });
    },
  });
}
