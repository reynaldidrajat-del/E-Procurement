import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient, normalizeApiArray } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  Vendor,
  VendorContact,
  VendorBankAccount,
  VendorDocument,
  VendorDetail,
  VendorCompleteness,
  UpdateVendorProfileRequest,
  CreateContactRequest,
  UpdateContactRequest,
  CreateBankAccountRequest,
  UpdateBankAccountRequest,
  DocumentType,
} from '../types';

const VENDOR_QUERY_KEY = 'vendor';
const CONTACTS_QUERY_KEY = 'vendor-contacts';
const BANK_ACCOUNTS_QUERY_KEY = 'vendor-bank-accounts';
const DOCUMENTS_QUERY_KEY = 'vendor-documents';

const REQUIRED_VENDOR_DOCUMENTS: ReadonlyArray<{ type: DocumentType; label: string }> = [
  { type: 'nib', label: 'NIB' },
  { type: 'npwp', label: 'NPWP' },
  { type: 'bank_statement', label: 'Bank Statement' },
];

type VendorDetailResponse = Omit<VendorDetail, 'contacts' | 'bankAccounts' | 'documents'> & {
  contacts?: VendorContact[] | null;
  bankAccounts?: VendorBankAccount[] | null;
  documents?: VendorDocument[] | null;
};

interface UploadedFileResponse {
  id?: string;
  originalName?: string;
  original_name?: string;
  mimeType?: string;
  mime_type?: string;
  sizeBytes?: number;
  size_bytes?: number;
}

interface NormalizedUploadedFile {
  id: string;
  originalName: string;
  mimeType: string;
  sizeBytes: number;
}

function normalizeUploadedFile(file: UploadedFileResponse): NormalizedUploadedFile {
  const id = file.id;
  const originalName = file.originalName ?? file.original_name ?? file.id ?? 'Uploaded file';
  const mimeType = file.mimeType ?? file.mime_type;
  const sizeBytes = file.sizeBytes ?? file.size_bytes;

  if (!id || !mimeType || typeof sizeBytes !== 'number') {
    throw new Error('Upload succeeded, but the file metadata was incomplete. Please try uploading again.');
  }

  return {
    id,
    originalName,
    mimeType,
    sizeBytes,
  };
}

function toProfilePayload(data: UpdateVendorProfileRequest) {
  return {
    vendor_name: data.vendorName,
    entity_type: data.entityType,
    nib: data.nib,
    npwp: data.npwp,
    registered_address: data.registeredAddress,
    operational_address: data.operationalAddress,
    website: data.website,
    company_email: data.companyEmail,
    company_phone: data.companyPhone,
    year_established: data.yearEstablished,
    employee_count: data.employeeCount,
    service_coverage_area: data.serviceCoverageArea,
  };
}

function toContactPayload(data: CreateContactRequest | UpdateContactRequest) {
  return {
    name: data.name,
    position: data.position,
    email: data.email,
    phone: data.phone,
    contact_type: data.contactType,
  };
}

function toBankAccountPayload(data: CreateBankAccountRequest | UpdateBankAccountRequest) {
  return {
    bank_name: data.bankName,
    account_number: data.accountNumber,
    holder_name: data.holderName,
    currency: data.currency,
    branch: data.branch,
  };
}

function normalizeBankAccount(account: VendorBankAccount): VendorBankAccount {
  return {
    ...account,
    accountNumber: account.accountNumber ?? account.accountNumberMask ?? '',
  };
}

function normalizeVendorDetail(detail: VendorDetailResponse): VendorDetail {
  return {
    ...detail,
    contacts: normalizeApiArray(detail.contacts),
    bankAccounts: normalizeApiArray(detail.bankAccounts).map(normalizeBankAccount),
    documents: normalizeApiArray(detail.documents),
  };
}

async function getVendorDetail(vendorId: string): Promise<VendorDetail> {
  const response = await apiClient.get<ApiResponse<VendorDetailResponse>>(`/vendors/${vendorId}`);
  return normalizeVendorDetail(response.data.data);
}

function invalidateVendorProfileQueries(queryClient: ReturnType<typeof useQueryClient>, vendorId: string) {
  void queryClient.invalidateQueries({ queryKey: [VENDOR_QUERY_KEY, vendorId] });
  void queryClient.invalidateQueries({ queryKey: [CONTACTS_QUERY_KEY, vendorId] });
  void queryClient.invalidateQueries({ queryKey: [BANK_ACCOUNTS_QUERY_KEY, vendorId] });
  void queryClient.invalidateQueries({ queryKey: [DOCUMENTS_QUERY_KEY, vendorId] });
}

export function useVendorProfile(vendorId: string) {
  return useQuery({
    queryKey: [VENDOR_QUERY_KEY, vendorId],
    queryFn: async () => getVendorDetail(vendorId),
    enabled: !!vendorId,
  });
}

export function useUpdateVendorProfile(vendorId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: UpdateVendorProfileRequest) => {
      const response = await apiClient.put<ApiResponse<Vendor>>(
        `/vendors/${vendorId}/profile`,
        toProfilePayload(data),
      );
      return response.data.data;
    },
    onSuccess: () => {
      invalidateVendorProfileQueries(queryClient, vendorId);
    },
  });
}

export function useVendorContacts(vendorId: string) {
  return useQuery({
    queryKey: [CONTACTS_QUERY_KEY, vendorId],
    queryFn: async () => {
      const vendor = await getVendorDetail(vendorId);
      return vendor.contacts;
    },
    enabled: !!vendorId,
  });
}

export function useCreateContact(vendorId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateContactRequest) => {
      const response = await apiClient.post<ApiResponse<VendorContact>>(
        `/vendors/${vendorId}/contacts`,
        toContactPayload(data),
      );
      return response.data.data;
    },
    onSuccess: () => {
      invalidateVendorProfileQueries(queryClient, vendorId);
    },
  });
}

export function useUpdateContact(vendorId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ contactId, data }: { contactId: string; data: UpdateContactRequest }) => {
      const response = await apiClient.put<ApiResponse<VendorContact>>(
        `/vendors/${vendorId}/contacts/${contactId}`,
        toContactPayload(data),
      );
      return response.data.data;
    },
    onSuccess: () => {
      invalidateVendorProfileQueries(queryClient, vendorId);
    },
  });
}

export function useDeleteContact(vendorId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (contactId: string) => {
      await apiClient.delete(`/vendors/${vendorId}/contacts/${contactId}`);
    },
    onSuccess: () => {
      invalidateVendorProfileQueries(queryClient, vendorId);
    },
  });
}

export function useVendorBankAccounts(vendorId: string) {
  return useQuery({
    queryKey: [BANK_ACCOUNTS_QUERY_KEY, vendorId],
    queryFn: async () => {
      const vendor = await getVendorDetail(vendorId);
      return vendor.bankAccounts;
    },
    enabled: !!vendorId,
  });
}

export function useCreateBankAccount(vendorId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateBankAccountRequest) => {
      const response = await apiClient.post<ApiResponse<VendorBankAccount>>(
        `/vendors/${vendorId}/bank-accounts`,
        toBankAccountPayload(data),
      );
      return normalizeBankAccount(response.data.data);
    },
    onSuccess: () => {
      invalidateVendorProfileQueries(queryClient, vendorId);
    },
  });
}

export function useUpdateBankAccount(vendorId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ accountId, data }: { accountId: string; data: UpdateBankAccountRequest }) => {
      const response = await apiClient.put<ApiResponse<VendorBankAccount>>(
        `/vendors/${vendorId}/bank-accounts/${accountId}`,
        toBankAccountPayload(data),
      );
      return normalizeBankAccount(response.data.data);
    },
    onSuccess: () => {
      invalidateVendorProfileQueries(queryClient, vendorId);
    },
  });
}

export function useDeleteBankAccount(vendorId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (accountId: string) => {
      await apiClient.delete(`/vendors/${vendorId}/bank-accounts/${accountId}`);
    },
    onSuccess: () => {
      invalidateVendorProfileQueries(queryClient, vendorId);
    },
  });
}

export function useVendorDocuments(vendorId: string) {
  return useQuery({
    queryKey: [DOCUMENTS_QUERY_KEY, vendorId],
    queryFn: async () => {
      const vendor = await getVendorDetail(vendorId);
      return vendor.documents;
    },
    enabled: !!vendorId,
  });
}

export function useUploadDocument(vendorId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ file, documentType, issueDate, expiryDate }: {
      file: File;
      documentType: DocumentType;
      issueDate?: string | undefined;
      expiryDate?: string | undefined;
    }) => {
      const formData = new FormData();
      formData.append('file', file);

      const fileResponse = await apiClient.post<ApiResponse<UploadedFileResponse>>(
        '/files/upload',
        formData,
        { headers: { 'Content-Type': 'multipart/form-data' } },
      );

      const uploadedFile = normalizeUploadedFile(fileResponse.data.data);
      const response = await apiClient.post<ApiResponse<VendorDocument>>(
        `/vendors/${vendorId}/documents`,
        {
          document_type: documentType,
          file_id: uploadedFile.id,
          issue_date: issueDate,
          expiry_date: expiryDate,
          file_size: uploadedFile.sizeBytes,
          mime_type: uploadedFile.mimeType,
        },
      );

      return {
        ...response.data.data,
        fileName: uploadedFile.originalName,
      };
    },
    onSuccess: () => {
      invalidateVendorProfileQueries(queryClient, vendorId);
    },
  });
}

export function useDeleteDocument(vendorId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (documentId: string) => {
      await apiClient.delete(`/vendors/${vendorId}/documents/${documentId}`);
    },
    onSuccess: () => {
      invalidateVendorProfileQueries(queryClient, vendorId);
    },
  });
}

export function useSubmitVendor(vendorId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async () => {
      const response = await apiClient.post<ApiResponse<Vendor>>(
        `/vendors/${vendorId}/submit`,
      );
      return response.data.data;
    },
    onSuccess: () => {
      invalidateVendorProfileQueries(queryClient, vendorId);
    },
  });
}

export function useVendorCompleteness(vendorId: string) {
  return useQuery({
    queryKey: [VENDOR_QUERY_KEY, vendorId, 'completeness'],
    queryFn: async () => {
      const profile = await getVendorDetail(vendorId);
      const contacts = profile.contacts;
      const bankAccounts = profile.bankAccounts;
      const documents = profile.documents;

      const missingFields: string[] = [];

      if (!profile.vendorName) missingFields.push('Company Name');
      if (!profile.entityType) missingFields.push('Entity Type');
      if (!profile.nib) missingFields.push('NIB');
      if (!profile.npwp) missingFields.push('NPWP');
      if (!profile.registeredAddress) missingFields.push('Registered Address');
      if (!profile.companyEmail) missingFields.push('Company Email');

      const profileComplete = missingFields.length === 0;
      const hasContacts = contacts.length >= 1;
      const hasBankAccounts = bankAccounts.length >= 1;
      const uploadedDocumentTypes = new Set(
        documents
          .filter((document) => document.verificationStatus !== 'rejected')
          .map((document) => document.documentType),
      );
      const missingRequiredDocuments = REQUIRED_VENDOR_DOCUMENTS.filter(
        (document) => !uploadedDocumentTypes.has(document.type),
      );
      const hasDocuments = missingRequiredDocuments.length === 0;

      if (!hasContacts) missingFields.push('At least 1 contact');
      if (!hasBankAccounts) missingFields.push('At least 1 bank account');
      for (const document of missingRequiredDocuments) {
        missingFields.push(`Required document: ${document.label}`);
      }

      const completeness: VendorCompleteness = {
        profileComplete,
        hasContacts,
        hasBankAccounts,
        hasDocuments,
        isReady: profileComplete && hasContacts && hasBankAccounts && hasDocuments,
        missingFields,
      };

      return completeness;
    },
    enabled: !!vendorId,
  });
}
