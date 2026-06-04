import { z } from 'zod';

export const registerVendorSchema = z.object({
  vendorName: z
    .string()
    .min(1, 'Company name is required')
    .max(200, 'Company name must not exceed 200 characters'),
  companyEmail: z
    .string()
    .min(1, 'Email is required')
    .email('Please enter a valid email address'),
  password: z
    .string()
    .min(8, 'Password must be at least 8 characters')
    .max(128, 'Password must not exceed 128 characters'),
  confirmPassword: z
    .string()
    .min(1, 'Please confirm your password'),
}).refine((data) => data.password === data.confirmPassword, {
  message: 'Passwords do not match',
  path: ['confirmPassword'],
});

export type RegisterVendorFormValues = z.infer<typeof registerVendorSchema>;

export const verifyEmailSchema = z.object({
  token: z
    .string()
    .min(1, 'Verification token is required'),
});

export type VerifyEmailFormValues = z.infer<typeof verifyEmailSchema>;

export const vendorProfileSchema = z.object({
  vendorName: z
    .string()
    .min(1, 'Company name is required')
    .max(200, 'Company name must not exceed 200 characters'),
  entityType: z
    .string()
    .min(1, 'Entity type is required'),
  nib: z
    .string()
    .min(1, 'NIB is required')
    .max(50, 'NIB must not exceed 50 characters'),
  npwp: z
    .string()
    .min(1, 'NPWP is required')
    .max(50, 'NPWP must not exceed 50 characters'),
  registeredAddress: z
    .string()
    .min(1, 'Registered address is required')
    .max(500, 'Address must not exceed 500 characters'),
  operationalAddress: z
    .string()
    .max(500, 'Address must not exceed 500 characters')
    .optional(),
  website: z
    .string()
    .max(255, 'Website must not exceed 255 characters')
    .url('Please enter a valid URL')
    .optional()
    .or(z.literal('')),
  companyEmail: z
    .string()
    .min(1, 'Company email is required')
    .email('Please enter a valid email address'),
  companyPhone: z
    .string()
    .max(50, 'Phone must not exceed 50 characters')
    .optional(),
  yearEstablished: z
    .number()
    .int('Year must be a whole number')
    .min(1800, 'Year must be 1800 or later')
    .max(new Date().getFullYear(), `Year cannot exceed ${new Date().getFullYear()}`)
    .optional(),
  employeeCount: z
    .number()
    .int('Employee count must be a whole number')
    .min(1, 'Employee count must be at least 1')
    .max(999999, 'Employee count must not exceed 999,999')
    .optional(),
  serviceCoverageArea: z
    .string()
    .max(1000, 'Service coverage area must not exceed 1000 characters')
    .optional(),
});

export type VendorProfileFormValues = z.infer<typeof vendorProfileSchema>;

export const contactSchema = z.object({
  name: z
    .string()
    .min(1, 'Contact name is required')
    .max(200, 'Name must not exceed 200 characters'),
  position: z
    .string()
    .max(100, 'Position must not exceed 100 characters')
    .optional(),
  email: z
    .string()
    .email('Please enter a valid email address')
    .optional()
    .or(z.literal('')),
  phone: z
    .string()
    .max(50, 'Phone must not exceed 50 characters')
    .optional(),
  contactType: z.enum(['sales', 'finance', 'technical', 'legal'], {
    required_error: 'Contact type is required',
  }),
});

export type ContactFormValues = z.infer<typeof contactSchema>;

export const bankAccountSchema = z.object({
  bankName: z
    .string()
    .min(1, 'Bank name is required')
    .max(200, 'Bank name must not exceed 200 characters'),
  accountNumber: z
    .string()
    .min(1, 'Account number is required')
    .max(50, 'Account number must not exceed 50 characters'),
  holderName: z
    .string()
    .min(1, 'Account holder name is required')
    .max(200, 'Holder name must not exceed 200 characters'),
  currency: z
    .string()
    .min(1, 'Currency is required')
    .max(10, 'Currency must not exceed 10 characters'),
  branch: z
    .string()
    .max(200, 'Branch must not exceed 200 characters')
    .optional(),
});

export type BankAccountFormValues = z.infer<typeof bankAccountSchema>;

export const documentUploadSchema = z.object({
  documentType: z.enum([
    'nib',
    'npwp',
    'bank_statement',
    'pkp',
    'company_deed',
    'sbu',
    'iso_certificate',
    'hse_certificate',
    'product_certificate',
    'principal_letter',
    'insurance_certificate',
  ], {
    required_error: 'Document type is required',
  }),
  issueDate: z.string().optional(),
  expiryDate: z.string().optional(),
});

export type DocumentUploadFormValues = z.infer<typeof documentUploadSchema>;

export const catalogMaterialSchema = z.object({
  category: z
    .string()
    .min(1, 'Category is required'),
  subcategory: z
    .string()
    .optional(),
  name: z
    .string()
    .min(1, 'Material name is required')
    .max(200, 'Name must not exceed 200 characters'),
  brand: z
    .string()
    .max(200, 'Brand must not exceed 200 characters')
    .optional(),
  specification: z
    .string()
    .max(1000, 'Specification must not exceed 1000 characters')
    .optional(),
  unit: z
    .string()
    .max(50, 'Unit must not exceed 50 characters')
    .optional(),
  indicativePrice: z
    .number()
    .min(0, 'Price must be positive')
    .optional(),
  currency: z
    .string()
    .max(10, 'Currency must not exceed 10 characters')
    .optional(),
  priceValidityDays: z
    .number()
    .int('Must be a whole number')
    .min(1, 'Validity must be at least 1 day')
    .optional(),
});

export type CatalogMaterialFormValues = z.infer<typeof catalogMaterialSchema>;

export const catalogServiceSchema = z.object({
  category: z
    .string()
    .min(1, 'Category is required'),
  serviceName: z
    .string()
    .min(1, 'Service name is required')
    .max(200, 'Name must not exceed 200 characters'),
  scopeDescription: z
    .string()
    .max(2000, 'Scope description must not exceed 2000 characters')
    .optional(),
  experienceYears: z
    .number()
    .int('Must be a whole number')
    .min(0, 'Experience must be 0 or more')
    .optional(),
  manpowerCapacity: z
    .number()
    .int('Must be a whole number')
    .min(0, 'Capacity must be 0 or more')
    .optional(),
  serviceCoverageArea: z
    .string()
    .max(1000, 'Coverage area must not exceed 1000 characters')
    .optional(),
  certifications: z
    .string()
    .max(1000, 'Certifications must not exceed 1000 characters')
    .optional(),
});

export type CatalogServiceFormValues = z.infer<typeof catalogServiceSchema>;

// --- Internal Dashboard Schemas ---

export const vendorStatusOptions = [
  { value: 'draft', label: 'Draft' },
  { value: 'submitted', label: 'Submitted' },
  { value: 'under_review', label: 'Under Review' },
  { value: 'registered', label: 'Registered' },
  { value: 'qualified', label: 'Qualified' },
  { value: 'preferred', label: 'Preferred' },
  { value: 'restricted', label: 'Restricted' },
  { value: 'suspended', label: 'Suspended' },
  { value: 'blacklisted', label: 'Blacklisted' },
] as const;

export const updateVendorStatusSchema = z.object({
  status: z.enum([
    'draft',
    'submitted',
    'under_review',
    'registered',
    'qualified',
    'preferred',
    'restricted',
    'suspended',
    'blacklisted',
  ], { required_error: 'Status is required' }),
  reason: z.string().max(1000, 'Reason must not exceed 1000 characters').optional(),
});

export type UpdateVendorStatusFormValues = z.infer<typeof updateVendorStatusSchema>;

export const reviewDocumentSchema = z.object({
  verificationStatus: z.enum(['verified', 'rejected'], {
    required_error: 'Verification decision is required',
  }),
  rejectionReason: z.string().max(1000, 'Reason must not exceed 1000 characters').optional(),
}).refine(
  (data) => data.verificationStatus !== 'rejected' || (data.rejectionReason && data.rejectionReason.length >= 10),
  {
    message: 'Rejection reason is required (minimum 10 characters)',
    path: ['rejectionReason'],
  },
);

export type ReviewDocumentFormValues = z.infer<typeof reviewDocumentSchema>;

export const reviewBankAccountSchema = z.object({
  verificationStatus: z.enum(['verified', 'rejected'], {
    required_error: 'Verification decision is required',
  }),
  rejectionReason: z.string().max(1000, 'Reason must not exceed 1000 characters').optional(),
}).refine(
  (data) => data.verificationStatus !== 'rejected' || (data.rejectionReason && data.rejectionReason.length >= 10),
  {
    message: 'Rejection reason is required (minimum 10 characters)',
    path: ['rejectionReason'],
  },
);

export type ReviewBankAccountFormValues = z.infer<typeof reviewBankAccountSchema>;

export const approveCatalogItemSchema = z.object({
  unspscCode: z.string().max(50, 'UNSPSC code must not exceed 50 characters').optional(),
  internalCategory: z.string().max(200, 'Internal category must not exceed 200 characters').optional(),
});

export type ApproveCatalogItemFormValues = z.infer<typeof approveCatalogItemSchema>;

export const rejectCatalogItemSchema = z.object({
  reason: z
    .string()
    .min(10, 'Rejection reason must be at least 10 characters')
    .max(1000, 'Rejection reason must not exceed 1000 characters'),
});

export type RejectCatalogItemFormValues = z.infer<typeof rejectCatalogItemSchema>;

// File validation constants
export const DOCUMENT_MAX_SIZE_BYTES = 10 * 1024 * 1024; // 10MB
export const DOCUMENT_ACCEPTED_TYPES = ['application/pdf', 'image/jpeg', 'image/jpg', 'image/png'];
export const DOCUMENT_ACCEPTED_EXTENSIONS = ['.pdf', '.jpg', '.jpeg', '.png'];

export const BULK_UPLOAD_MAX_SIZE_BYTES = 5 * 1024 * 1024; // 5MB
export const BULK_UPLOAD_MAX_ROWS = 500;
export const BULK_UPLOAD_ACCEPTED_TYPES = [
  'text/csv',
  'application/vnd.ms-excel',
  'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
];

export const MAX_CONTACTS = 20;
export const MAX_BANK_ACCOUNTS = 5;
