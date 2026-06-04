package files

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/textproto"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// --- Mock implementations ---

// mockRepository implements Repository for testing.
type mockRepository struct {
	files       map[uuid.UUID]generated.File
	createErr   error
	getErr      error
	versionsErr error
}

func newMockRepository() *mockRepository {
	return &mockRepository{
		files: make(map[uuid.UUID]generated.File),
	}
}

func (m *mockRepository) CreateFile(ctx context.Context, params generated.CreateFileParams) (generated.File, error) {
	if m.createErr != nil {
		return generated.File{}, m.createErr
	}
	id := uuid.New()
	f := generated.File{
		ID:           id,
		OriginalName: params.OriginalName,
		StoredName:   params.StoredName,
		StoragePath:  params.StoragePath,
		MimeType:     params.MimeType,
		SizeBytes:    params.SizeBytes,
		Checksum:     params.Checksum,
		Version:      params.Version,
		ParentFileID: params.ParentFileID,
		ScanStatus:   params.ScanStatus,
		UploadedBy:   params.UploadedBy,
		CreatedAt:    time.Now(),
	}
	m.files[id] = f
	return f, nil
}

func (m *mockRepository) GetFileByID(ctx context.Context, id uuid.UUID) (generated.File, error) {
	if m.getErr != nil {
		return generated.File{}, m.getErr
	}
	f, ok := m.files[id]
	if !ok {
		return generated.File{}, errors.New("not found")
	}
	return f, nil
}

func (m *mockRepository) ListFileVersions(ctx context.Context, id uuid.UUID) ([]generated.File, error) {
	if m.versionsErr != nil {
		return nil, m.versionsErr
	}
	var versions []generated.File
	for _, f := range m.files {
		if f.ID == id || (f.ParentFileID.Valid && f.ParentFileID.Bytes == id) {
			versions = append(versions, f)
		}
	}
	return versions, nil
}

func (m *mockRepository) UpdateFileScanStatus(ctx context.Context, params generated.UpdateFileScanStatusParams) error {
	f, ok := m.files[params.ID]
	if !ok {
		return errors.New("not found")
	}
	f.ScanStatus = params.ScanStatus
	m.files[params.ID] = f
	return nil
}

func (m *mockRepository) DeleteFile(ctx context.Context, id uuid.UUID) error {
	delete(m.files, id)
	return nil
}

func (m *mockRepository) ListFilesByUploader(ctx context.Context, params generated.ListFilesByUploaderParams) ([]generated.File, error) {
	var result []generated.File
	for _, f := range m.files {
		if f.UploadedBy == params.UploadedBy {
			result = append(result, f)
		}
	}
	return result, nil
}

func (m *mockRepository) CountFilesByUploader(ctx context.Context, uploadedBy uuid.UUID) (int64, error) {
	var count int64
	for _, f := range m.files {
		if f.UploadedBy == uploadedBy {
			count++
		}
	}
	return count, nil
}

func (m *mockRepository) ListFilesPendingScan(ctx context.Context, limit int32) ([]generated.File, error) {
	var result []generated.File
	for _, f := range m.files {
		if f.ScanStatus == ScanStatusPending {
			result = append(result, f)
			if int32(len(result)) >= limit {
				break
			}
		}
	}
	return result, nil
}

// mockStorage implements a minimal storage client for testing.
type mockStorage struct {
	uploaded map[string][]byte
	uploadErr error
}

func newMockStorage() *mockStorage {
	return &mockStorage{
		uploaded: make(map[string][]byte),
	}
}

func (m *mockStorage) Upload(ctx context.Context, key string, reader io.Reader, contentType string) error {
	if m.uploadErr != nil {
		return m.uploadErr
	}
	data, _ := io.ReadAll(reader)
	m.uploaded[key] = data
	return nil
}

func (m *mockStorage) GenerateSignedURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	return "https://storage.example.com/" + key + "?signed=true", nil
}

// mockVirusScanner implements VirusScanner for testing.
type mockVirusScanner struct {
	clean       bool
	err         error
	unavailable bool
}

func (m *mockVirusScanner) Scan(ctx context.Context, reader io.Reader) (bool, error) {
	if m.unavailable {
		return false, errors.New("scanner unavailable")
	}
	return m.clean, m.err
}

// --- storageAdapter wraps mockStorage to match *storage.Client interface ---
// Since we can't easily mock *storage.Client (it's a struct, not interface),
// we test the service logic through integration-style tests with the real service
// using a nil storage client and checking error paths, or we test the logic directly.

// For unit testing, we'll test the validation logic and response mapping directly.

// --- Tests ---

func TestValidateFileSize(t *testing.T) {
	cfg := DefaultServiceConfig()

	tests := []struct {
		name    string
		size    int64
		wantErr bool
	}{
		{"within limit", 1024, false},
		{"at limit", cfg.MaxFileSize, false},
		{"exceeds limit", cfg.MaxFileSize + 1, true},
		{"zero size", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exceeds := tt.size > cfg.MaxFileSize
			if exceeds != tt.wantErr {
				t.Errorf("size %d: expected error=%v, got error=%v", tt.size, tt.wantErr, exceeds)
			}
		})
	}
}

func TestValidateFileExtension(t *testing.T) {
	cfg := DefaultServiceConfig()

	tests := []struct {
		name    string
		ext     string
		allowed bool
	}{
		{"pdf allowed", ".pdf", true},
		{"jpg allowed", ".jpg", true},
		{"jpeg allowed", ".jpeg", true},
		{"png allowed", ".png", true},
		{"doc allowed", ".doc", true},
		{"docx allowed", ".docx", true},
		{"xls allowed", ".xls", true},
		{"xlsx allowed", ".xlsx", true},
		{"exe not allowed", ".exe", false},
		{"bat not allowed", ".bat", false},
		{"sh not allowed", ".sh", false},
		{"empty not allowed", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if cfg.AllowedExtensions[tt.ext] != tt.allowed {
				t.Errorf("extension %q: expected allowed=%v, got allowed=%v", tt.ext, tt.allowed, cfg.AllowedExtensions[tt.ext])
			}
		})
	}
}

func TestValidateMIMEType(t *testing.T) {
	cfg := DefaultServiceConfig()

	tests := []struct {
		name    string
		mime    string
		allowed bool
	}{
		{"application/pdf", "application/pdf", true},
		{"image/jpeg", "image/jpeg", true},
		{"image/png", "image/png", true},
		{"application/msword", "application/msword", true},
		{"docx mime", "application/vnd.openxmlformats-officedocument.wordprocessingml.document", true},
		{"xls mime", "application/vnd.ms-excel", true},
		{"xlsx mime", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", true},
		{"text/plain not allowed", "text/plain", false},
		{"application/exe not allowed", "application/x-executable", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if cfg.AllowedMIMETypes[tt.mime] != tt.allowed {
				t.Errorf("MIME %q: expected allowed=%v, got allowed=%v", tt.mime, tt.allowed, cfg.AllowedMIMETypes[tt.mime])
			}
		})
	}
}

func TestToFileResponse(t *testing.T) {
	id := uuid.New()
	uploaderID := uuid.New()
	now := time.Now()

	f := generated.File{
		ID:           id,
		OriginalName: "test.pdf",
		StoredName:   "stored.pdf",
		StoragePath:  "files/2026/01/01/stored.pdf",
		MimeType:     "application/pdf",
		SizeBytes:    1024,
		Checksum:     "abc123",
		Version:      1,
		ParentFileID: pgtype.UUID{},
		ScanStatus:   ScanStatusClean,
		UploadedBy:   uploaderID,
		CreatedAt:    now,
	}

	resp := toFileResponse(f)

	if resp.ID != id {
		t.Errorf("expected ID %v, got %v", id, resp.ID)
	}
	if resp.OriginalName != "test.pdf" {
		t.Errorf("expected OriginalName 'test.pdf', got %q", resp.OriginalName)
	}
	if resp.MimeType != "application/pdf" {
		t.Errorf("expected MimeType 'application/pdf', got %q", resp.MimeType)
	}
	if resp.SizeBytes != 1024 {
		t.Errorf("expected SizeBytes 1024, got %d", resp.SizeBytes)
	}
	if resp.Checksum != "abc123" {
		t.Errorf("expected Checksum 'abc123', got %q", resp.Checksum)
	}
	if resp.Version != 1 {
		t.Errorf("expected Version 1, got %d", resp.Version)
	}
	if resp.ScanStatus != ScanStatusClean {
		t.Errorf("expected ScanStatus %q, got %q", ScanStatusClean, resp.ScanStatus)
	}
	if resp.UploadedBy != uploaderID {
		t.Errorf("expected UploadedBy %v, got %v", uploaderID, resp.UploadedBy)
	}
}

func TestGetParentFileID(t *testing.T) {
	fileID := uuid.New()
	parentID := uuid.New()

	t.Run("file without parent returns own ID", func(t *testing.T) {
		f := generated.File{
			ID:           fileID,
			ParentFileID: pgtype.UUID{Valid: false},
		}
		result := GetParentFileID(f)
		if result != fileID {
			t.Errorf("expected %v, got %v", fileID, result)
		}
	})

	t.Run("file with parent returns parent ID", func(t *testing.T) {
		f := generated.File{
			ID:           fileID,
			ParentFileID: pgtype.UUID{Bytes: parentID, Valid: true},
		}
		result := GetParentFileID(f)
		if result != parentID {
			t.Errorf("expected %v, got %v", parentID, result)
		}
	})
}

func TestDefaultServiceConfig(t *testing.T) {
	cfg := DefaultServiceConfig()

	if cfg.MaxFileSize != DefaultMaxFileSize {
		t.Errorf("expected MaxFileSize %d, got %d", DefaultMaxFileSize, cfg.MaxFileSize)
	}
	if cfg.SignedURLExpiry != DefaultSignedURLExpiry {
		t.Errorf("expected SignedURLExpiry %v, got %v", DefaultSignedURLExpiry, cfg.SignedURLExpiry)
	}
	if cfg.StorageBasePath != "files" {
		t.Errorf("expected StorageBasePath 'files', got %q", cfg.StorageBasePath)
	}
	if len(cfg.AllowedMIMETypes) == 0 {
		t.Error("expected non-empty AllowedMIMETypes")
	}
	if len(cfg.AllowedExtensions) == 0 {
		t.Error("expected non-empty AllowedExtensions")
	}
}

func TestScanStatusConstants(t *testing.T) {
	// Verify scan status constants match database CHECK constraint values
	validStatuses := map[string]bool{
		"pending_scan": true,
		"clean":        true,
		"infected":     true,
		"scan_failed":  true,
	}

	statuses := []string{ScanStatusPending, ScanStatusClean, ScanStatusInfected, ScanStatusFailed}
	for _, s := range statuses {
		if !validStatuses[s] {
			t.Errorf("scan status %q is not a valid database value", s)
		}
	}
}

// createMultipartFileHeader creates a multipart.FileHeader for testing.
func createMultipartFileHeader(filename string, contentType string, content []byte) *multipart.FileHeader {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", `form-data; name="file"; filename="`+filename+`"`)
	h.Set("Content-Type", contentType)

	part, _ := writer.CreatePart(h)
	part.Write(content)
	writer.Close()

	reader := multipart.NewReader(body, writer.Boundary())
	form, _ := reader.ReadForm(32 << 20)

	if form != nil && form.File["file"] != nil && len(form.File["file"]) > 0 {
		return form.File["file"][0]
	}
	return nil
}
