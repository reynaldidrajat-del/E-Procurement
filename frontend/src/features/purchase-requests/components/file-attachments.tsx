import { useCallback, useRef, useState } from 'react';
import { Button } from '@/components/ui';
import { formatLocaleDate } from '@/lib/utils';
import { useUploadPRAttachment, usePRAttachments } from '../hooks/use-purchase-requests';
import {
  ALLOWED_EXTENSIONS,
  ALLOWED_FILE_TYPES,
  MAX_FILE_SIZE,
  MAX_ATTACHMENTS,
} from '../types';

interface FileAttachmentsProps {
  prId: string;
  isEditable: boolean;
}

interface FileError {
  fileName: string;
  message: string;
}

export function FileAttachments({ prId, isEditable }: FileAttachmentsProps) {
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [fileErrors, setFileErrors] = useState<FileError[]>([]);
  const uploadAttachment = useUploadPRAttachment(prId);
  const { data: attachments, isLoading } = usePRAttachments(prId);

  const currentCount = attachments?.length ?? 0;
  const canUpload = isEditable && currentCount < MAX_ATTACHMENTS;

  const validateFile = useCallback((file: File): string | null => {
    if (file.size > MAX_FILE_SIZE) {
      return `File exceeds maximum size of 25MB (${(file.size / 1024 / 1024).toFixed(1)}MB)`;
    }

    const extension = '.' + file.name.split('.').pop()?.toLowerCase();
    const isValidExtension = ALLOWED_EXTENSIONS.some((ext) => ext === extension);
    const isValidType = ALLOWED_FILE_TYPES.some((type) => type === file.type);

    if (!isValidExtension && !isValidType) {
      return 'File type not allowed. Accepted: PDF, DOCX, XLSX, JPG, PNG';
    }

    return null;
  }, []);

  const handleFileSelect = useCallback(
    (event: React.ChangeEvent<HTMLInputElement>) => {
      const files = event.target.files;
      if (!files || files.length === 0) return;

      setFileErrors([]);
      const errors: FileError[] = [];
      const remainingSlots = MAX_ATTACHMENTS - currentCount;

      if (files.length > remainingSlots) {
        errors.push({
          fileName: '',
          message: `Can only upload ${remainingSlots} more file(s). Maximum ${MAX_ATTACHMENTS} attachments per PR.`,
        });
        setFileErrors(errors);
        return;
      }

      for (let i = 0; i < files.length; i++) {
        const file = files[i] as File;
        const error = validateFile(file);
        if (error) {
          errors.push({ fileName: file.name, message: error });
        } else {
          uploadAttachment.mutate(file);
        }
      }

      if (errors.length > 0) {
        setFileErrors(errors);
      }

      // Reset input
      if (fileInputRef.current) {
        fileInputRef.current.value = '';
      }
    },
    [currentCount, uploadAttachment, validateFile],
  );

  const formatFileSize = (bytes: number): string => {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
  };

  const getFileIcon = (mimeType: string): string => {
    if (mimeType === 'application/pdf') return '📄';
    if (mimeType.includes('word')) return '📝';
    if (mimeType.includes('spreadsheet') || mimeType.includes('excel')) return '📊';
    if (mimeType.startsWith('image/')) return '🖼️';
    return '📎';
  };

  return (
    <div className="space-y-3">
      <div className="flex items-center justify-between">
        <h3 className="text-base font-semibold text-secondary-900">
          Attachments ({currentCount}/{MAX_ATTACHMENTS})
        </h3>
        {canUpload && (
          <Button
            variant="outline"
            size="sm"
            onClick={() => fileInputRef.current?.click()}
            isLoading={uploadAttachment.isPending}
          >
            Upload File
          </Button>
        )}
      </div>

      <p className="text-xs text-secondary-500">
        Accepted: PDF, DOCX, XLSX, JPG, PNG. Max 25MB per file. Max 20 files.
      </p>

      <input
        ref={fileInputRef}
        type="file"
        className="hidden"
        accept=".pdf,.docx,.xlsx,.jpg,.jpeg,.png"
        multiple
        onChange={handleFileSelect}
      />

      {/* File errors */}
      {fileErrors.length > 0 && (
        <div className="rounded-md bg-red-50 p-3">
          {fileErrors.map((err, index) => (
            <p key={index} className="text-sm text-red-700">
              {err.fileName && <span className="font-medium">{err.fileName}: </span>}
              {err.message}
            </p>
          ))}
        </div>
      )}

      {uploadAttachment.error && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          Failed to upload file. Please try again.
        </div>
      )}

      {/* Attachments list */}
      {isLoading ? (
        <div className="flex justify-center py-4">
          <div className="h-5 w-5 animate-spin rounded-full border-2 border-primary-600 border-t-transparent" />
        </div>
      ) : attachments && attachments.length > 0 ? (
        <ul className="divide-y divide-secondary-100 rounded-md border border-secondary-200">
          {attachments.map((attachment) => (
            <li
              key={attachment.id}
              className="flex items-center justify-between px-3 py-2"
            >
              <div className="flex items-center gap-2">
                <span className="text-lg">{getFileIcon(attachment.mime_type)}</span>
                <div>
                  <p className="text-sm font-medium text-secondary-900">
                    {attachment.file_name}
                  </p>
                  <p className="text-xs text-secondary-500">
                    {formatFileSize(attachment.file_size)}
                  </p>
                </div>
              </div>
              <p className="text-xs text-secondary-400">
                {formatLocaleDate(attachment.uploaded_at)}
              </p>
            </li>
          ))}
        </ul>
      ) : (
        <p className="py-4 text-center text-sm text-secondary-500">
          No attachments uploaded yet.
        </p>
      )}
    </div>
  );
}
