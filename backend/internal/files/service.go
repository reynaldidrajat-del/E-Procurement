package files

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/pkg/storage"
	"github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// StorageClient is a local alias for the storage backend interface.
type StorageClient = storage.StorageBackend

// Scan status constants.
const (
	ScanStatusPending  = "pending_scan"
	ScanStatusClean    = "clean"
	ScanStatusInfected = "infected"
	ScanStatusFailed   = "scan_failed"
)

// Default configuration values.
const (
	DefaultMaxFileSize    int64 = 25 * 1024 * 1024 // 25 MB
	MinMaxFileSize        int64 = 1 * 1024 * 1024  // 1 MB
	MaxMaxFileSize        int64 = 100 * 1024 * 1024 // 100 MB
	DefaultSignedURLExpiry      = 15 * time.Minute
)

// Default allowed MIME types whitelist.
var DefaultAllowedMIMETypes = map[string]bool{
	"application/pdf":                                                          true,
	"image/jpeg":                                                               true,
	"image/png":                                                                true,
	"application/msword":                                                       true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document":  true,
	"application/vnd.ms-excel":                                                 true,
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":        true,
}

// Default allowed file extensions whitelist.
var DefaultAllowedExtensions = map[string]bool{
	".pdf":  true,
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".doc":  true,
	".docx": true,
	".xls":  true,
	".xlsx": true,
}

// Errors returned by the service layer.
var (
	ErrFileNotFound       = errors.New("file not found")
	ErrFileTooLarge       = errors.New("file exceeds maximum allowed size")
	ErrFileTypeNotAllowed = errors.New("file type is not allowed")
	ErrFileInfected       = errors.New("file is infected and has been quarantined")
	ErrFilePendingScan    = errors.New("file is pending virus scan and not available for download")
	ErrVersionNotFound    = errors.New("file version not found")
	ErrInvalidFileID      = errors.New("invalid file ID")
)

// VirusScanner defines the interface for virus scanning integration.
type VirusScanner interface {
	// Scan scans the file content for viruses.
	// Returns true if the file is clean, false if infected.
	// Returns an error if the scanner is unavailable.
	Scan(ctx context.Context, reader io.Reader) (clean bool, err error)
}

// ServiceConfig holds configurable settings for the file service.
type ServiceConfig struct {
	MaxFileSize       int64
	AllowedMIMETypes  map[string]bool
	AllowedExtensions map[string]bool
	SignedURLExpiry    time.Duration
	StorageBasePath   string
}

// DefaultServiceConfig returns the default service configuration.
func DefaultServiceConfig() ServiceConfig {
	return ServiceConfig{
		MaxFileSize:       DefaultMaxFileSize,
		AllowedMIMETypes:  DefaultAllowedMIMETypes,
		AllowedExtensions: DefaultAllowedExtensions,
		SignedURLExpiry:    DefaultSignedURLExpiry,
		StorageBasePath:   "files",
	}
}

// FileResponse represents the API response for a file.
type FileResponse struct {
	ID           uuid.UUID `json:"id"`
	OriginalName string    `json:"original_name"`
	MimeType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	Checksum     string    `json:"checksum"`
	Version      int32     `json:"version"`
	ScanStatus   string    `json:"scan_status"`
	UploadedBy   uuid.UUID `json:"uploaded_by"`
	CreatedAt    time.Time `json:"created_at"`
}

// DownloadResponse represents the response for a file download request.
type DownloadResponse struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Service defines the business logic interface for file operations.
type Service interface {
	Upload(ctx context.Context, file multipart.File, header *multipart.FileHeader, uploaderID uuid.UUID, parentFileID *uuid.UUID) (*FileResponse, error)
	GetDownloadURL(ctx context.Context, fileID uuid.UUID) (*DownloadResponse, error)
	ListVersions(ctx context.Context, fileID uuid.UUID) ([]FileResponse, error)
	GetVersion(ctx context.Context, fileID uuid.UUID, version int32) (*FileResponse, error)
}

// service implements the Service interface.
type service struct {
	repo    Repository
	storage StorageClient
	scanner VirusScanner
	config  ServiceConfig
}

// NewService creates a new file service.
func NewService(repo Repository, storageClient StorageClient, scanner VirusScanner, cfg ServiceConfig) Service {
	return &service{
		repo:    repo,
		storage: storageClient,
		scanner: scanner,
		config:  cfg,
	}
}

// Upload handles file upload with size/type validation and virus scanning.
func (s *service) Upload(ctx context.Context, file multipart.File, header *multipart.FileHeader, uploaderID uuid.UUID, parentFileID *uuid.UUID) (*FileResponse, error) {
	// Validate file size
	if header.Size > s.config.MaxFileSize {
		return nil, ErrFileTooLarge
	}

	// Validate file extension
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !s.config.AllowedExtensions[ext] {
		return nil, ErrFileTypeNotAllowed
	}

	// Validate MIME type
	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	if !s.config.AllowedMIMETypes[mimeType] {
		return nil, ErrFileTypeNotAllowed
	}

	// Read file content for checksum calculation
	content, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("read file content: %w", err)
	}

	// Calculate SHA-256 checksum
	hash := sha256.Sum256(content)
	checksum := hex.EncodeToString(hash[:])

	// Generate stored name and path
	storedName := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	storagePath := fmt.Sprintf("%s/%s/%s", s.config.StorageBasePath, time.Now().UTC().Format("2006/01/02"), storedName)

	// Determine version number
	var version int32 = 1
	var parentID pgtype.UUID
	if parentFileID != nil {
		// Get the latest version for this parent
		versions, err := s.repo.ListFileVersions(ctx, *parentFileID)
		if err != nil {
			return nil, fmt.Errorf("list file versions: %w", err)
		}
		if len(versions) > 0 {
			// Find the highest version number
			for _, v := range versions {
				if v.Version >= version {
					version = v.Version + 1
				}
			}
		}
		parentID = pgtype.UUID{Bytes: *parentFileID, Valid: true}
	}

	// Perform virus scan
	scanStatus := ScanStatusClean
	if s.scanner != nil {
		// Reset reader position using content bytes
		scanReader := strings.NewReader(string(content))
		clean, scanErr := s.scanner.Scan(ctx, scanReader)
		if scanErr != nil {
			// Scanner unavailable - hold in pending_scan status
			log.Warn().Err(scanErr).Str("file", header.Filename).Msg("virus scanner unavailable, holding file in pending_scan")
			scanStatus = ScanStatusPending
		} else if !clean {
			// File is infected - quarantine
			log.Warn().Str("file", header.Filename).Msg("virus detected in uploaded file, quarantining")
			scanStatus = ScanStatusInfected
		} else {
			scanStatus = ScanStatusClean
		}
	} else {
		// No scanner configured - mark as clean (development mode)
		log.Debug().Str("file", header.Filename).Msg("no virus scanner configured, marking file as clean")
	}

	// Upload to S3 storage (even infected files are stored for quarantine/audit)
	contentReader := strings.NewReader(string(content))
	if err := s.storage.Upload(ctx, storagePath, contentReader, mimeType); err != nil {
		return nil, fmt.Errorf("upload to storage: %w", err)
	}

	// Create file record in database
	params := generated.CreateFileParams{
		OriginalName: header.Filename,
		StoredName:   storedName,
		StoragePath:  storagePath,
		MimeType:     mimeType,
		SizeBytes:    header.Size,
		Checksum:     checksum,
		Version:      version,
		ParentFileID: parentID,
		ScanStatus:   scanStatus,
		UploadedBy:   uploaderID,
	}

	dbFile, err := s.repo.CreateFile(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create file record: %w", err)
	}

	log.Info().
		Str("file_id", dbFile.ID.String()).
		Str("original_name", header.Filename).
		Int64("size_bytes", header.Size).
		Str("scan_status", scanStatus).
		Int32("version", version).
		Msg("file uploaded successfully")

	// If infected, return error after storing (for quarantine purposes)
	if scanStatus == ScanStatusInfected {
		return nil, ErrFileInfected
	}

	return toFileResponse(dbFile), nil
}

// GetDownloadURL generates a signed URL for downloading a file.
func (s *service) GetDownloadURL(ctx context.Context, fileID uuid.UUID) (*DownloadResponse, error) {
	// Get file record
	dbFile, err := s.repo.GetFileByID(ctx, fileID)
	if err != nil {
		return nil, ErrFileNotFound
	}

	// Check scan status - only allow download of clean files
	switch dbFile.ScanStatus {
	case ScanStatusInfected:
		return nil, ErrFileInfected
	case ScanStatusPending, ScanStatusFailed:
		return nil, ErrFilePendingScan
	}

	// Generate signed URL
	url, err := s.storage.GenerateSignedURL(ctx, dbFile.StoragePath, s.config.SignedURLExpiry)
	if err != nil {
		return nil, fmt.Errorf("generate signed URL: %w", err)
	}

	return &DownloadResponse{
		URL:       url,
		ExpiresAt: time.Now().UTC().Add(s.config.SignedURLExpiry),
	}, nil
}

// ListVersions returns all versions of a file.
func (s *service) ListVersions(ctx context.Context, fileID uuid.UUID) ([]FileResponse, error) {
	// Get the root file to determine the parent
	dbFile, err := s.repo.GetFileByID(ctx, fileID)
	if err != nil {
		return nil, ErrFileNotFound
	}

	// Use the root file ID for version listing
	rootID := GetParentFileID(dbFile)

	versions, err := s.repo.ListFileVersions(ctx, rootID)
	if err != nil {
		return nil, fmt.Errorf("list file versions: %w", err)
	}

	result := make([]FileResponse, 0, len(versions))
	for _, v := range versions {
		result = append(result, *toFileResponse(v))
	}

	return result, nil
}

// GetVersion returns a specific version of a file.
func (s *service) GetVersion(ctx context.Context, fileID uuid.UUID, version int32) (*FileResponse, error) {
	// Get the root file to determine the parent
	dbFile, err := s.repo.GetFileByID(ctx, fileID)
	if err != nil {
		return nil, ErrFileNotFound
	}

	// Use the root file ID for version listing
	rootID := GetParentFileID(dbFile)

	versions, err := s.repo.ListFileVersions(ctx, rootID)
	if err != nil {
		return nil, fmt.Errorf("list file versions: %w", err)
	}

	for _, v := range versions {
		if v.Version == version {
			return toFileResponse(v), nil
		}
	}

	return nil, ErrVersionNotFound
}

// toFileResponse converts a database File to a FileResponse.
func toFileResponse(f generated.File) *FileResponse {
	return &FileResponse{
		ID:           f.ID,
		OriginalName: f.OriginalName,
		MimeType:     f.MimeType,
		SizeBytes:    f.SizeBytes,
		Checksum:     f.Checksum,
		Version:      f.Version,
		ScanStatus:   f.ScanStatus,
		UploadedBy:   f.UploadedBy,
		CreatedAt:    f.CreatedAt,
	}
}
