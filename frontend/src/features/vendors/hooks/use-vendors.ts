import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient, normalizeApiArray } from '@/lib/api';
import type { ApiResponse, PaginatedResponse } from '@/types';
import type {
  Vendor,
  VendorDetail,
  VendorListQueryParams,
  VendorDocumentRule,
  VendorDuplicateCandidate,
  VendorDuplicateQuery,
  UpdateVendorStatusRequest,
  ReviewDocumentRequest,
  ReviewBankAccountRequest,
} from '../types';

const VENDORS_QUERY_KEY = 'vendors';

type VendorDetailResponse = Omit<VendorDetail, 'contacts' | 'bankAccounts' | 'documents'> & {
  contacts?: VendorDetail['contacts'] | null;
  bankAccounts?: VendorDetail['bankAccounts'] | null;
  documents?: VendorDetail['documents'] | null;
};

function normalizeVendorDetail(detail: VendorDetailResponse): VendorDetail {
  return {
    ...detail,
    contacts: normalizeApiArray(detail.contacts),
    bankAccounts: normalizeApiArray(detail.bankAccounts).map((account) => ({
      ...account,
      accountNumber: account.accountNumber ?? account.accountNumberMask ?? '',
    })),
    documents: normalizeApiArray(detail.documents),
  };
}

export function useVendors(params?: VendorListQueryParams) {
  return useQuery({
    queryKey: [VENDORS_QUERY_KEY, params],
    queryFn: async () => {
      const response = await apiClient.get<PaginatedResponse<Vendor>>('/vendors', {
        params,
      });
      return {
        ...response.data,
        data: normalizeApiArray(response.data.data),
      };
    },
  });
}

export function useVendor(id: string) {
  return useQuery({
    queryKey: [VENDORS_QUERY_KEY, id],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<VendorDetailResponse>>(`/vendors/${id}`);
      return normalizeVendorDetail(response.data.data);
    },
    enabled: !!id,
  });
}

export function useVendorDocumentRules() {
  return useQuery({
    queryKey: [VENDORS_QUERY_KEY, 'document-rules'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<VendorDocumentRule[]>>(
        '/vendors/document-rules',
      );
      return response.data.data;
    },
  });
}

export function useVendorDuplicateCandidates(params: VendorDuplicateQuery) {
  const hasAnyParam = Boolean(params.vendorName || params.companyEmail || params.nib || params.npwp);

  return useQuery({
    queryKey: [VENDORS_QUERY_KEY, 'duplicates', params],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<VendorDuplicateCandidate[]>>(
        '/vendors/duplicates',
        {
          params: {
            vendor_name: params.vendorName,
            company_email: params.companyEmail,
            nib: params.nib,
            npwp: params.npwp,
          },
        },
      );
      return response.data.data;
    },
    enabled: hasAnyParam,
  });
}

export function useUpdateVendorStatus(id: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: UpdateVendorStatusRequest) => {
      const response = await apiClient.patch<ApiResponse<Vendor>>(
        `/vendors/${id}/status`,
        data,
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [VENDORS_QUERY_KEY] });
    },
  });
}

export function useReviewDocument(vendorId: string, documentId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: ReviewDocumentRequest) => {
      const response = await apiClient.patch<ApiResponse<unknown>>(
        `/vendors/${vendorId}/documents/${documentId}/review`,
        {
          verification_status: data.verificationStatus,
          rejection_reason: data.rejectionReason,
        },
      );
      return response.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [VENDORS_QUERY_KEY, vendorId] });
    },
  });
}

export function useReviewBankAccount(vendorId: string, bankAccountId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: ReviewBankAccountRequest) => {
      const response = await apiClient.patch<ApiResponse<unknown>>(
        `/vendors/${vendorId}/bank-accounts/${bankAccountId}/review`,
        {
          verification_status: data.verificationStatus,
          rejection_reason: data.rejectionReason,
        },
      );
      return response.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [VENDORS_QUERY_KEY, vendorId] });
    },
  });
}
