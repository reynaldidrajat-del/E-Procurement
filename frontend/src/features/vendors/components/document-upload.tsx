import { useState, useRef } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select, Badge, Card, CardContent, CardHeader, CardTitle } from '@/components/ui';
import { getApiErrorMessage } from '@/lib/api';
import {
  documentUploadSchema,
  type DocumentUploadFormValues,
  DOCUMENT_MAX_SIZE_BYTES,
  DOCUMENT_ACCEPTED_TYPES,
  DOCUMENT_ACCEPTED_EXTENSIONS,
} from '../schemas/vendor-schema';
import { useVendorDocuments, useUploadDocument, useDeleteDocument } from '../hooks/use-vendor-profile';
import type { VendorDocument } from '../types';

const DOCUMENT_TYPE_OPTIONS = [
  { value: 'nib', label: 'NIB' },
  { value: 'npwp', label: 'NPWP' },
  { value: 'bank_statement', label: 'Bank Statement' },
  { value: 'pkp', label: 'PKP' },
  { value: 'company_deed', label: 'Company Deed (Akta)' },
  { value: 'sbu', label: 'SBU' },
  { value: 'iso_certificate', label: 'ISO Certificate' },
  { value: 'hse_certificate', label: 'HSE Certificate' },
  { value: 'product_certificate', label: 'Product Certificate' },
  { value: 'principal_letter', label: 'Principal Letter' },
  { value: 'insurance_certificate', label: 'Insurance Certificate' },
];

interface DocumentUploadProps {
  vendorId: string;
}

function getFileExtension(fileName: string): string {
  const lastDotIndex = fileName.lastIndexOf('.');
  return lastDotIndex >= 0 ? fileName.slice(lastDotIndex).toLowerCase() : '';
}

function isAcceptedDocumentFile(file: File): boolean {
  const hasAcceptedType = DOCUMENT_ACCEPTED_TYPES.includes(file.type);
  const hasAcceptedExtension = DOCUMENT_ACCEPTED_EXTENSIONS.includes(getFileExtension(file.name));

  return hasAcceptedType || hasAcceptedExtension;
}

export function DocumentUpload({ vendorId }: DocumentUploadProps) {
  const { data: documents, isLoading } = useVendorDocuments(vendorId);
  const uploadDocumentMutation = useUploadDocument(vendorId);
  const deleteDocumentMutation = useDeleteDocument(vendorId);

  const [showForm, setShowForm] = useState(false);
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [fileError, setFileError] = useState<string | null>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<DocumentUploadFormValues>({
    resolver: zodResolver(documentUploadSchema),
    defaultValues: {
      documentType: 'nib',
      issueDate: '',
      expiryDate: '',
    },
  });

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    setFileError(null);
    uploadDocumentMutation.reset();

    if (!file) {
      setSelectedFile(null);
      return;
    }

    // Validate file size
    if (file.size > DOCUMENT_MAX_SIZE_BYTES) {
      setFileError(`File size exceeds 10MB limit. Current size: ${(file.size / (1024 * 1024)).toFixed(1)}MB`);
      setSelectedFile(null);
      return;
    }

    // Validate file type
    if (!isAcceptedDocumentFile(file)) {
      setFileError('Invalid file type. Only PDF, JPG, and PNG files are accepted.');
      setSelectedFile(null);
      return;
    }

    setSelectedFile(file);
  };

  const onSubmit = (data: DocumentUploadFormValues) => {
    if (!selectedFile) {
      setFileError('Please select a file to upload.');
      return;
    }

    uploadDocumentMutation.mutate(
      {
        file: selectedFile,
        documentType: data.documentType,
        issueDate: data.issueDate || undefined,
        expiryDate: data.expiryDate || undefined,
      },
      {
        onSuccess: () => {
          setShowForm(false);
          setSelectedFile(null);
          setFileError(null);
          reset();
          if (fileInputRef.current) {
            fileInputRef.current.value = '';
          }
        },
      },
    );
  };

  const handleDelete = (documentId: string) => {
    if (window.confirm('Are you sure you want to remove this document?')) {
      deleteDocumentMutation.mutate(documentId);
    }
  };

  const getVerificationBadgeVariant = (status: string) => {
    switch (status) {
      case 'verified': return 'success' as const;
      case 'rejected': return 'danger' as const;
      default: return 'default' as const;
    }
  };

  const getDocumentTypeLabel = (type: string) => {
    return DOCUMENT_TYPE_OPTIONS.find((opt) => opt.value === type)?.label ?? type;
  };

  if (isLoading) {
    return <div className="animate-pulse rounded-md bg-secondary-100 p-4 h-32" />;
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h3 className="text-lg font-medium text-secondary-900">Documents</h3>
          <p className="text-sm text-secondary-500">
            {documents?.length ?? 0} documents uploaded. Required: NIB, NPWP, and Bank Statement.
            Max 10MB per file (PDF, JPG, PNG).
          </p>
        </div>
        <Button size="sm" variant="outline" onClick={() => setShowForm(true)}>
          Upload Document
        </Button>
      </div>

      {showForm && (
        <Card>
          <CardHeader>
            <CardTitle>Upload Document</CardTitle>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleSubmit(onSubmit)} className="space-y-4" noValidate>
              <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                <Select
                  label="Document Type *"
                  options={DOCUMENT_TYPE_OPTIONS}
                  error={errors.documentType?.message}
                  {...register('documentType')}
                />
                <div>
                  <label className="mb-1 block text-sm font-medium text-secondary-700">
                    File * (PDF, JPG, PNG - max 10MB)
                  </label>
                  <input
                    ref={fileInputRef}
                    type="file"
                    accept={DOCUMENT_ACCEPTED_EXTENSIONS.join(',')}
                    onChange={handleFileChange}
                    className="block w-full text-sm text-secondary-500 file:mr-4 file:rounded-md file:border-0 file:bg-primary-50 file:px-4 file:py-2 file:text-sm file:font-medium file:text-primary-700 hover:file:bg-primary-100"
                  />
                  {fileError && (
                    <p className="mt-1 text-sm text-red-600" role="alert">{fileError}</p>
                  )}
                  {selectedFile && (
                    <p className="mt-1 text-sm text-secondary-500">
                      Selected: {selectedFile.name} ({(selectedFile.size / (1024 * 1024)).toFixed(2)}MB)
                    </p>
                  )}
                </div>
                <Input
                  label="Issue Date"
                  type="date"
                  error={errors.issueDate?.message}
                  {...register('issueDate')}
                />
                <Input
                  label="Expiry Date"
                  type="date"
                  error={errors.expiryDate?.message}
                  {...register('expiryDate')}
                />
              </div>
              {uploadDocumentMutation.error && (
                <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
                  {getApiErrorMessage(uploadDocumentMutation.error, 'Failed to upload document. Please try again.')}
                </div>
              )}
              {deleteDocumentMutation.error && (
                <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
                  {getApiErrorMessage(deleteDocumentMutation.error, 'Failed to remove document. Please try again.')}
                </div>
              )}
              <div className="flex gap-2">
                <Button type="submit" size="sm" isLoading={uploadDocumentMutation.isPending}>
                  Upload
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant="ghost"
                  onClick={() => {
                    setShowForm(false);
                    setSelectedFile(null);
                    setFileError(null);
                    uploadDocumentMutation.reset();
                  }}
                >
                  Cancel
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      )}

      {documents && documents.length > 0 && (
        <div className="space-y-2">
          {documents.map((doc: VendorDocument) => (
            <div
              key={doc.id}
              className="flex items-center justify-between rounded-md border border-secondary-200 p-3"
            >
              <div className="flex-1">
                <div className="flex items-center gap-2">
                  <span className="font-medium text-secondary-900">
                    {getDocumentTypeLabel(doc.documentType)}
                  </span>
                  <Badge variant={getVerificationBadgeVariant(doc.verificationStatus)}>
                    {doc.verificationStatus}
                  </Badge>
                </div>
                <div className="mt-1 text-sm text-secondary-500">
                  {doc.fileName && <span>{doc.fileName}</span>}
                  {doc.issueDate && <span className="ml-3">Issued: {doc.issueDate}</span>}
                  {doc.expiryDate && <span className="ml-3">Expires: {doc.expiryDate}</span>}
                </div>
                {doc.rejectionReason && (
                  <p className="mt-1 text-sm text-red-600">Rejection: {doc.rejectionReason}</p>
                )}
              </div>
              <div className="flex gap-1">
                <Button size="sm" variant="ghost" onClick={() => handleDelete(doc.id)}>
                  Remove
                </Button>
              </div>
            </div>
          ))}
        </div>
      )}

      {documents && documents.length === 0 && !showForm && (
        <div className="rounded-md border border-dashed border-secondary-300 p-6 text-center">
          <p className="text-sm text-secondary-500">No documents uploaded yet. Upload NIB, NPWP, and Bank Statement to proceed.</p>
        </div>
      )}
    </div>
  );
}
