// Pages
export { VendorsPage } from './pages/vendors-page';
export { VendorDetailPage } from './pages/vendor-detail-page';
export { CatalogApprovalPage } from './pages/catalog-approval-page';

// Internal Dashboard Components
export { VendorList } from './components/vendor-list';
export { VendorDetailPanel } from './components/vendor-detail-panel';
export { VendorReviewWorkflow } from './components/vendor-review-workflow';
export { VendorStatusManagement } from './components/vendor-status-management';
export { CatalogApproval } from './components/catalog-approval';

// Vendor Portal Components
export { RegistrationForm } from './components/registration-form';
export { EmailVerification } from './components/email-verification';
export { VendorProfileForm } from './components/vendor-profile-form';
export { ContactsManagement } from './components/contacts-management';
export { BankAccountsManagement } from './components/bank-accounts-management';
export { DocumentUpload } from './components/document-upload';

// Internal Dashboard Hooks
export { useVendors, useVendor, useUpdateVendorStatus, useReviewDocument, useReviewBankAccount } from './hooks/use-vendors';
export { useCatalogItems, useCatalogItem, useApproveCatalogItem, useRejectCatalogItem } from './hooks/use-vendor-catalog';

// Vendor Portal Hooks
export { useVendorMaterials, useCreateMaterial, useBulkUploadMaterials, useDeleteMaterial } from './hooks/use-vendor-catalog';
export { useVendorServices, useCreateService, useDeleteService, useCatalogSearch } from './hooks/use-vendor-catalog';
export { useRegisterVendor, useVerifyEmail } from './hooks/use-vendor-registration';
export { useVendorProfile, useUpdateVendorProfile, useSubmitVendor, useVendorCompleteness } from './hooks/use-vendor-profile';

// Types
export type {
  Vendor,
  VendorDetail,
  VendorContact,
  VendorBankAccount,
  VendorDocument,
  VendorStatus,
  CatalogItem,
  CatalogItemStatus,
  CatalogItemType,
  CatalogMaterial,
  CatalogService,
  VendorListQueryParams,
  CatalogListQueryParams,
  BankVerificationStatus,
  DocumentVerificationStatus,
  ContactType,
} from './types';
