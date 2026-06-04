import type { BaseEntity } from '@/types';

export type VendorStatus =
  | 'draft'
  | 'submitted'
  | 'under_review'
  | 'registered'
  | 'qualified'
  | 'preferred'
  | 'restricted'
  | 'suspended'
  | 'blacklisted';

export type ContactType = 'sales' | 'finance' | 'technical' | 'legal';

export type BankVerificationStatus = 'pending' | 'verified' | 'rejected';

export type DocumentVerificationStatus = 'pending' | 'verified' | 'rejected';

export type DocumentType =
  | 'nib'
  | 'npwp'
  | 'bank_statement'
  | 'pkp'
  | 'company_deed'
  | 'sbu'
  | 'iso_certificate'
  | 'hse_certificate'
  | 'product_certificate'
  | 'principal_letter'
  | 'insurance_certificate';

export type CatalogItemStatus = 'draft' | 'submitted' | 'approved' | 'rejected';

export interface Vendor extends BaseEntity {
  vendorName: string;
  entityType: string | undefined;
  nib: string | undefined;
  npwp: string | undefined;
  registeredAddress: string | undefined;
  operationalAddress: string | undefined;
  website: string | undefined;
  companyEmail: string;
  companyPhone: string | undefined;
  yearEstablished: number | undefined;
  employeeCount: number | undefined;
  serviceCoverageArea: string | undefined;
  status: VendorStatus;
  emailVerified: boolean;
  cumulativePerformanceScore: number | undefined;
  riskScore: number | undefined;
  riskLevel: 'low' | 'medium' | 'high' | 'restricted' | undefined;
}

export interface VendorContact extends BaseEntity {
  vendorId: string;
  name: string;
  position: string | undefined;
  email: string | undefined;
  phone: string | undefined;
  contactType: ContactType;
}

export interface VendorBankAccount extends BaseEntity {
  vendorId: string;
  bankName: string;
  accountNumber: string;
  accountNumberMask?: string | undefined;
  holderName: string;
  currency: string;
  branch: string | undefined;
  verificationStatus: BankVerificationStatus;
  rejectionReason: string | undefined;
}

export interface VendorDocument extends BaseEntity {
  vendorId: string;
  documentType: DocumentType;
  fileId: string;
  fileName: string | undefined;
  issueDate: string | undefined;
  expiryDate: string | undefined;
  verificationStatus: DocumentVerificationStatus;
  rejectionReason: string | undefined;
}

export interface CatalogMaterial extends BaseEntity {
  vendorId: string;
  category: string;
  subcategory: string | undefined;
  name: string;
  brand: string | undefined;
  specification: string | undefined;
  unit: string | undefined;
  indicativePrice: number | undefined;
  currency: string | undefined;
  priceValidityDays: number | undefined;
  status: CatalogItemStatus;
  rejectionReason: string | undefined;
}

export interface CatalogService extends BaseEntity {
  vendorId: string;
  category: string;
  serviceName: string;
  scopeDescription: string | undefined;
  experienceYears: number | undefined;
  manpowerCapacity: number | undefined;
  serviceCoverageArea: string | undefined;
  certifications: string | undefined;
  status: CatalogItemStatus;
  rejectionReason: string | undefined;
}

export interface BulkUploadResult {
  totalRows: number;
  successCount: number;
  errorCount: number;
  errors: BulkUploadError[] | undefined;
}

export interface BulkUploadError {
  row: number;
  field: string;
  message: string;
}

// Request types
export interface RegisterVendorRequest {
  vendorName: string;
  companyEmail: string;
  password: string;
}

export interface VerifyEmailRequest {
  token: string;
}

export interface UpdateVendorProfileRequest {
  vendorName: string;
  entityType?: string | undefined;
  nib?: string | undefined;
  npwp?: string | undefined;
  registeredAddress?: string | undefined;
  operationalAddress?: string | undefined;
  website?: string | undefined;
  companyEmail: string;
  companyPhone?: string | undefined;
  yearEstablished?: number | undefined;
  employeeCount?: number | undefined;
  serviceCoverageArea?: string | undefined;
}

export interface CreateContactRequest {
  name: string;
  position?: string | undefined;
  email?: string | undefined;
  phone?: string | undefined;
  contactType: ContactType;
}

export interface UpdateContactRequest {
  name: string;
  position?: string | undefined;
  email?: string | undefined;
  phone?: string | undefined;
  contactType: ContactType;
}

export interface CreateBankAccountRequest {
  bankName: string;
  accountNumber: string;
  holderName: string;
  currency: string;
  branch?: string | undefined;
}

export interface UpdateBankAccountRequest {
  bankName: string;
  accountNumber: string;
  holderName: string;
  currency: string;
  branch?: string | undefined;
}

export interface UploadDocumentRequest {
  documentType: DocumentType;
  file: File;
  issueDate?: string | undefined;
  expiryDate?: string | undefined;
}

export interface CreateCatalogMaterialRequest {
  category: string;
  subcategory?: string | undefined;
  name: string;
  brand?: string | undefined;
  specification?: string | undefined;
  unit?: string | undefined;
  indicativePrice?: number | undefined;
  currency?: string | undefined;
  priceValidityDays?: number | undefined;
}

export interface CreateCatalogServiceRequest {
  category: string;
  serviceName: string;
  scopeDescription?: string | undefined;
  experienceYears?: number | undefined;
  manpowerCapacity?: number | undefined;
  serviceCoverageArea?: string | undefined;
  certifications?: string | undefined;
}

export interface VendorCompleteness {
  profileComplete: boolean;
  hasContacts: boolean;
  hasBankAccounts: boolean;
  hasDocuments: boolean;
  isReady: boolean;
  missingFields: string[];
}

export interface VendorDocumentRule {
  documentType: DocumentType;
  label: string;
  required: boolean;
  requiresExpiry: boolean;
  allowedMimeTypes: string[];
  maxSizeBytes: number;
}

export interface VendorDuplicateCandidate {
  vendorId: string;
  vendorName: string;
  companyEmail: string;
  status: VendorStatus;
  matchedFields: string[];
  score: number;
}

export interface VendorDuplicateQuery {
  vendorName?: string | undefined;
  companyEmail?: string | undefined;
  nib?: string | undefined;
  npwp?: string | undefined;
}

// Internal dashboard types

export type CatalogItemType = 'material' | 'service';

export interface VendorDetail extends Vendor {
  contacts: VendorContact[];
  bankAccounts: VendorBankAccount[];
  documents: VendorDocument[];
}

export interface CatalogItem extends BaseEntity {
  vendorId: string;
  vendorName: string | undefined;
  itemType: CatalogItemType;
  category: string;
  subcategory: string | undefined;
  name: string;
  brand: string | undefined;
  specification: string | undefined;
  unit: string | undefined;
  indicativePrice: number | undefined;
  currency: string | undefined;
  priceValidityDays: number | undefined;
  scopeDescription: string | undefined;
  experienceYears: number | undefined;
  manpowerCapacity: number | undefined;
  serviceCoverageArea: string | undefined;
  certifications: string | undefined;
  status: CatalogItemStatus;
  rejectionReason: string | undefined;
  unspscCode: string | undefined;
  approvedBy: string | undefined;
  approvedAt: string | undefined;
}

export interface VendorListQueryParams {
  page?: number;
  pageSize?: number;
  search?: string;
  status?: VendorStatus | undefined;
  sortBy?: string;
  sortDirection?: 'asc' | 'desc';
}

export interface CatalogListQueryParams {
  page?: number;
  pageSize?: number;
  search?: string;
  status?: CatalogItemStatus | undefined;
  itemType?: CatalogItemType | undefined;
  vendorId?: string | undefined;
}

export interface UpdateVendorStatusRequest {
  status: VendorStatus;
  reason?: string | undefined;
}

export interface ReviewDocumentRequest {
  verificationStatus: 'verified' | 'rejected';
  rejectionReason?: string | undefined;
}

export interface ReviewBankAccountRequest {
  verificationStatus: 'verified' | 'rejected';
  rejectionReason?: string | undefined;
}

export interface ApproveCatalogItemRequest {
  unspscCode?: string | undefined;
  internalCategory?: string | undefined;
}

export interface RejectCatalogItemRequest {
  reason: string;
}
