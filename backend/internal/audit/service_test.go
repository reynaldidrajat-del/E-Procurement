package audit

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
)

// mockRepository implements Repository for testing.
type mockRepository struct {
	logs           []AuditLogEntry
	createErr      error
	searchErr      error
	countErr       error
	exportErr      error
	partitionErr   error
	createCalled   int
	searchCalled   int
	countCalled    int
	exportCalled   int
	partitionCalls []time.Time
}

func newMockRepository() *mockRepository {
	return &mockRepository{
		logs: []AuditLogEntry{},
	}
}

func (m *mockRepository) CreateAuditLog(_ context.Context, params CreateAuditLogParams) error {
	m.createCalled++
	if m.createErr != nil {
		return m.createErr
	}
	entry := AuditLogEntry{
		ID:          uuid.New(),
		ActorID:     params.ActorID,
		ActorType:   params.ActorType,
		Action:      params.Action,
		ObjectType:  params.ObjectType,
		ObjectID:    params.ObjectID,
		BeforeState: params.BeforeState,
		AfterState:  params.AfterState,
		IPAddress:   params.IPAddress,
		UserAgent:   params.UserAgent,
		CreatedAt:   time.Now().UTC(),
	}
	m.logs = append(m.logs, entry)
	return nil
}

func (m *mockRepository) SearchAuditLogs(_ context.Context, _ SearchFilters, limit, offset int32) ([]AuditLogEntry, error) {
	m.searchCalled++
	if m.searchErr != nil {
		return nil, m.searchErr
	}
	start := int(offset)
	end := start + int(limit)
	if start >= len(m.logs) {
		return []AuditLogEntry{}, nil
	}
	if end > len(m.logs) {
		end = len(m.logs)
	}
	return m.logs[start:end], nil
}

func (m *mockRepository) CountAuditLogs(_ context.Context, _ SearchFilters) (int64, error) {
	m.countCalled++
	if m.countErr != nil {
		return 0, m.countErr
	}
	return int64(len(m.logs)), nil
}

func (m *mockRepository) SearchAuditLogsForExport(_ context.Context, _ SearchFilters, limit int32) ([]AuditLogEntry, error) {
	m.exportCalled++
	if m.exportErr != nil {
		return nil, m.exportErr
	}
	end := int(limit)
	if end > len(m.logs) {
		end = len(m.logs)
	}
	return m.logs[:end], nil
}

func (m *mockRepository) EnsurePartitionExists(_ context.Context, t time.Time) error {
	m.partitionCalls = append(m.partitionCalls, t)
	return m.partitionErr
}

func TestService_Log(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)

	input := LogInput{
		ActorID:    uuid.New(),
		ActorType:  "internal",
		Action:     "create",
		ObjectType: "project",
		ObjectID:   uuid.New(),
		BeforeState: nil,
		AfterState: map[string]string{"name": "Test Project"},
		IPAddress:  "192.168.1.1",
		UserAgent:  "Mozilla/5.0",
	}

	err := svc.Log(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if repo.createCalled != 1 {
		t.Errorf("expected CreateAuditLog called once, got %d", repo.createCalled)
	}

	if len(repo.logs) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(repo.logs))
	}

	entry := repo.logs[0]
	if entry.ActorID != input.ActorID {
		t.Errorf("expected actor_id %s, got %s", input.ActorID, entry.ActorID)
	}
	if entry.Action != "create" {
		t.Errorf("expected action 'create', got %s", entry.Action)
	}
	if entry.ObjectType != "project" {
		t.Errorf("expected object_type 'project', got %s", entry.ObjectType)
	}

	// Verify after_state was marshaled
	var afterState map[string]string
	if err := json.Unmarshal(entry.AfterState, &afterState); err != nil {
		t.Fatalf("failed to unmarshal after_state: %v", err)
	}
	if afterState["name"] != "Test Project" {
		t.Errorf("expected after_state name 'Test Project', got %s", afterState["name"])
	}
}

func TestService_Log_NilStates(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)

	input := LogInput{
		ActorID:     uuid.New(),
		ActorType:   "system",
		Action:      "login",
		ObjectType:  "session",
		ObjectID:    uuid.New(),
		BeforeState: nil,
		AfterState:  nil,
		IPAddress:   "10.0.0.1",
		UserAgent:   "curl/7.68",
	}

	err := svc.Log(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	entry := repo.logs[0]
	if entry.BeforeState != nil {
		t.Errorf("expected nil before_state, got %s", string(entry.BeforeState))
	}
	if entry.AfterState != nil {
		t.Errorf("expected nil after_state, got %s", string(entry.AfterState))
	}
}

func TestService_Search_Pagination(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)

	// Add 5 log entries
	for i := 0; i < 5; i++ {
		repo.logs = append(repo.logs, AuditLogEntry{
			ID:         uuid.New(),
			ActorID:    uuid.New(),
			ActorType:  "internal",
			Action:     "update",
			ObjectType: "vendor",
			ObjectID:   uuid.New(),
			CreatedAt:  time.Now().UTC(),
		})
	}

	result, err := svc.Search(context.Background(), SearchInput{
		Page:    1,
		PerPage: 2,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Total != 5 {
		t.Errorf("expected total 5, got %d", result.Total)
	}
	if result.TotalPages != 3 {
		t.Errorf("expected 3 total pages, got %d", result.TotalPages)
	}
	if len(result.Entries) != 2 {
		t.Errorf("expected 2 entries, got %d", len(result.Entries))
	}
	if result.Page != 1 {
		t.Errorf("expected page 1, got %d", result.Page)
	}
}

func TestService_Search_MaxPageSize(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)

	// Request more than max page size
	result, err := svc.Search(context.Background(), SearchInput{
		Page:    1,
		PerPage: 200, // exceeds MaxPageSize of 100
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.PerPage != int(MaxPageSize) {
		t.Errorf("expected per_page capped at %d, got %d", MaxPageSize, result.PerPage)
	}
}

func TestService_Search_DefaultPage(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)

	result, err := svc.Search(context.Background(), SearchInput{
		Page:    0, // invalid, should default to 1
		PerPage: 10,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Page != 1 {
		t.Errorf("expected page 1, got %d", result.Page)
	}
}

func TestService_Export_Excel(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)

	// Add entries
	repo.logs = append(repo.logs, AuditLogEntry{
		ID:          uuid.New(),
		ActorID:     uuid.New(),
		ActorType:   "internal",
		Action:      "create",
		ObjectType:  "project",
		ObjectID:    uuid.New(),
		BeforeState: nil,
		AfterState:  json.RawMessage(`{"name":"Test"}`),
		IPAddress:   "192.168.1.1",
		UserAgent:   "Mozilla/5.0",
		CreatedAt:   time.Now().UTC(),
	})

	result, err := svc.Export(context.Background(), ExportInput{
		Filters: SearchFilters{},
		Format:  ExportFormatExcel,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.RecordCount != 1 {
		t.Errorf("expected 1 record, got %d", result.RecordCount)
	}
	if result.ContentType != "text/csv" {
		t.Errorf("expected content type text/csv, got %s", result.ContentType)
	}
	if len(result.Data) == 0 {
		t.Error("expected non-empty data")
	}
}

func TestService_Export_InvalidFormat(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)

	_, err := svc.Export(context.Background(), ExportInput{
		Filters: SearchFilters{},
		Format:  "invalid",
	})
	if err == nil {
		t.Fatal("expected error for invalid format")
	}
}

func TestService_LogUnauthorizedAccess(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)

	actorID := uuid.New()
	err := svc.LogUnauthorizedAccess(
		context.Background(),
		actorID,
		"internal",
		"DELETE /api/v1/audit-logs/123",
		"192.168.1.100",
		"curl/7.68",
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if repo.createCalled != 1 {
		t.Errorf("expected CreateAuditLog called once, got %d", repo.createCalled)
	}

	entry := repo.logs[0]
	if entry.Action != "unauthorized_audit_access" {
		t.Errorf("expected action 'unauthorized_audit_access', got %s", entry.Action)
	}
	if entry.ObjectType != "audit_log" {
		t.Errorf("expected object_type 'audit_log', got %s", entry.ObjectType)
	}
	if entry.ActorID != actorID {
		t.Errorf("expected actor_id %s, got %s", actorID, entry.ActorID)
	}
}

func TestService_EnsurePartitions(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)

	err := svc.EnsurePartitions(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Should create partitions for current month + next 3 months
	if len(repo.partitionCalls) != 4 {
		t.Errorf("expected 4 partition calls, got %d", len(repo.partitionCalls))
	}
}

func TestEscapeCSV(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"simple", "simple"},
		{"", ""},
		{"has,comma", `"has,comma"`},
		{`has"quote`, `"has""quote"`},
		{"has\nnewline", `"has` + "\n" + `newline"`},
		{"no special chars", "no special chars"},
	}

	for _, tt := range tests {
		result := escapeCSV(tt.input)
		if result != tt.expected {
			t.Errorf("escapeCSV(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}
