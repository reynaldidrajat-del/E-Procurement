package rfq

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for the RFQ service.
type Repository interface {
	// RFQ CRUD
	CreateRFQ(ctx context.Context, arg db.CreateRFQParams) (db.Rfq, error)
	GetRFQByID(ctx context.Context, id uuid.UUID) (db.Rfq, error)
	ListRFQs(ctx context.Context, arg db.ListRFQsParams) ([]db.Rfq, error)
	ListRFQsByProject(ctx context.Context, arg db.ListRFQsByProjectParams) ([]db.Rfq, error)
	ListRFQsByStatus(ctx context.Context, arg db.ListRFQsByStatusParams) ([]db.Rfq, error)
	UpdateRFQStatus(ctx context.Context, id uuid.UUID, status string) error
	GetNextRFQSequence(ctx context.Context, year string) (int64, error)

	// RFQ Items
	CreateRFQItem(ctx context.Context, arg db.CreateRFQItemParams) (db.RfqItem, error)
	ListRFQItems(ctx context.Context, rfqID uuid.UUID) ([]db.RfqItem, error)

	// RFQ Vendors
	InviteVendorToRFQ(ctx context.Context, arg db.InviteVendorToRFQParams) (db.RfqVendor, error)
	ListRFQVendors(ctx context.Context, rfqID uuid.UUID) ([]db.RfqVendor, error)
	CountRFQVendors(ctx context.Context, rfqID uuid.UUID) (int64, error)

	// Vendor validation
	GetVendorByID(ctx context.Context, id uuid.UUID) (db.Vendor, error)

	// PR validation
	GetPurchaseRequestByID(ctx context.Context, id uuid.UUID) (db.PurchaseRequest, error)
	ListPRLineItems(ctx context.Context, prID uuid.UUID) ([]db.PrLineItem, error)

	// Project validation
	GetProjectByID(ctx context.Context, id uuid.UUID) (db.Project, error)
	GetWBSByID(ctx context.Context, id uuid.UUID) (db.Wb, error)
	GetCostCodeByID(ctx context.Context, id uuid.UUID) (db.CostCode, error)

	// Clarifications & Addendums (raw queries)
	CreateClarification(ctx context.Context, rfqID, vendorID uuid.UUID, question string) (Clarification, error)
	AnswerClarification(ctx context.Context, id uuid.UUID, answer string, visibility string, answeredBy uuid.UUID) (Clarification, error)
	ListClarifications(ctx context.Context, rfqID uuid.UUID) ([]Clarification, error)
	CreateAddendum(ctx context.Context, rfqID uuid.UUID, title, content string, extendDeadline *time.Time, issuedBy uuid.UUID) (Addendum, error)
	ListAddendums(ctx context.Context, rfqID uuid.UUID) ([]Addendum, error)

	// Route override
	CreateRouteOverride(ctx context.Context, rfqID uuid.UUID, originalRoute, newRoute, justification string, requestedBy uuid.UUID) (RouteOverride, error)
	ApproveRouteOverride(ctx context.Context, id uuid.UUID, approvedBy uuid.UUID) error
	GetPendingRouteOverride(ctx context.Context, rfqID uuid.UUID) (*RouteOverride, error)

	// Fewer vendors override
	CreateFewerVendorsOverride(ctx context.Context, rfqID uuid.UUID, justification string, requestedBy uuid.UUID) (FewerVendorsOverride, error)
	ApproveFewerVendorsOverride(ctx context.Context, id uuid.UUID, approvedBy uuid.UUID) error
	GetPendingFewerVendorsOverride(ctx context.Context, rfqID uuid.UUID) (*FewerVendorsOverride, error)
}

// Clarification represents an RFQ clarification question/answer.
type Clarification struct {
	ID         uuid.UUID  `json:"id"`
	RfqID      uuid.UUID  `json:"rfq_id"`
	VendorID   uuid.UUID  `json:"vendor_id"`
	Question   string     `json:"question"`
	Answer     *string    `json:"answer,omitempty"`
	Visibility string     `json:"visibility"`
	AnsweredBy *uuid.UUID `json:"answered_by,omitempty"`
	AnsweredAt *time.Time `json:"answered_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// Addendum represents an RFQ addendum issued to all vendors.
type Addendum struct {
	ID             uuid.UUID  `json:"id"`
	RfqID          uuid.UUID  `json:"rfq_id"`
	Title          string     `json:"title"`
	Content        string     `json:"content"`
	ExtendDeadline *time.Time `json:"extend_deadline,omitempty"`
	IssuedBy       uuid.UUID  `json:"issued_by"`
	CreatedAt      time.Time  `json:"created_at"`
}

// RouteOverride represents a procurement route override request.
type RouteOverride struct {
	ID            uuid.UUID  `json:"id"`
	RfqID         uuid.UUID  `json:"rfq_id"`
	OriginalRoute string     `json:"original_route"`
	NewRoute      string     `json:"new_route"`
	Justification string     `json:"justification"`
	Status        string     `json:"status"`
	RequestedBy   uuid.UUID  `json:"requested_by"`
	ApprovedBy    *uuid.UUID `json:"approved_by,omitempty"`
	ApprovedAt    *time.Time `json:"approved_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// FewerVendorsOverride represents a fewer-vendors override request.
type FewerVendorsOverride struct {
	ID            uuid.UUID  `json:"id"`
	RfqID         uuid.UUID  `json:"rfq_id"`
	Justification string     `json:"justification"`
	Status        string     `json:"status"`
	RequestedBy   uuid.UUID  `json:"requested_by"`
	ApprovedBy    *uuid.UUID `json:"approved_by,omitempty"`
	ApprovedAt    *time.Time `json:"approved_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// repository implements Repository using sqlc queries and raw SQL for custom tables.
type repository struct {
	queries *db.Queries
	dbtx    db.DBTX
}

// NewRepository creates a new RFQ repository.
func NewRepository(queries *db.Queries, dbtx db.DBTX) Repository {
	return &repository{queries: queries, dbtx: dbtx}
}

func (r *repository) CreateRFQ(ctx context.Context, arg db.CreateRFQParams) (db.Rfq, error) {
	return r.queries.CreateRFQ(ctx, arg)
}

func (r *repository) GetRFQByID(ctx context.Context, id uuid.UUID) (db.Rfq, error) {
	return r.queries.GetRFQByID(ctx, id)
}

func (r *repository) ListRFQs(ctx context.Context, arg db.ListRFQsParams) ([]db.Rfq, error) {
	return r.queries.ListRFQs(ctx, arg)
}

func (r *repository) ListRFQsByProject(ctx context.Context, arg db.ListRFQsByProjectParams) ([]db.Rfq, error) {
	return r.queries.ListRFQsByProject(ctx, arg)
}

func (r *repository) ListRFQsByStatus(ctx context.Context, arg db.ListRFQsByStatusParams) ([]db.Rfq, error) {
	return r.queries.ListRFQsByStatus(ctx, arg)
}

func (r *repository) UpdateRFQStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.queries.UpdateRFQStatus(ctx, db.UpdateRFQStatusParams{ID: id, Status: status})
}

func (r *repository) GetNextRFQSequence(ctx context.Context, year string) (int64, error) {
	query := `SELECT COALESCE(MAX(CAST(SUBSTRING(rfq_number FROM '^RFQ-[0-9]{4}-([0-9]+)$') AS INTEGER)), 0) + 1 FROM rfqs WHERE rfq_number LIKE 'RFQ-' || $1 || '-%'`
	row := r.dbtx.QueryRow(ctx, query, year)
	var seq int64
	err := row.Scan(&seq)
	return seq, err
}

func (r *repository) CreateRFQItem(ctx context.Context, arg db.CreateRFQItemParams) (db.RfqItem, error) {
	return r.queries.CreateRFQItem(ctx, arg)
}

func (r *repository) ListRFQItems(ctx context.Context, rfqID uuid.UUID) ([]db.RfqItem, error) {
	return r.queries.ListRFQItems(ctx, rfqID)
}

func (r *repository) InviteVendorToRFQ(ctx context.Context, arg db.InviteVendorToRFQParams) (db.RfqVendor, error) {
	return r.queries.InviteVendorToRFQ(ctx, arg)
}

func (r *repository) ListRFQVendors(ctx context.Context, rfqID uuid.UUID) ([]db.RfqVendor, error) {
	return r.queries.ListRFQVendors(ctx, rfqID)
}

func (r *repository) CountRFQVendors(ctx context.Context, rfqID uuid.UUID) (int64, error) {
	return r.queries.CountRFQVendors(ctx, rfqID)
}

func (r *repository) GetVendorByID(ctx context.Context, id uuid.UUID) (db.Vendor, error) {
	query := `SELECT id, vendor_name, entity_type, nib, npwp, registered_address, operational_address, website, company_email, company_phone, year_established, employee_count, service_coverage_area, status, email_verified, email_verification_token, email_verification_expires_at, cumulative_performance_score, risk_score, risk_level, created_at, updated_at FROM vendors WHERE id = $1`
	row := r.dbtx.QueryRow(ctx, query, id)
	var v db.Vendor
	err := row.Scan(
		&v.ID, &v.VendorName, &v.EntityType, &v.Nib, &v.Npwp,
		&v.RegisteredAddress, &v.OperationalAddress, &v.Website,
		&v.CompanyEmail, &v.CompanyPhone, &v.YearEstablished,
		&v.EmployeeCount, &v.ServiceCoverageArea, &v.Status,
		&v.EmailVerified, &v.EmailVerificationToken, &v.EmailVerificationExpiresAt,
		&v.CumulativePerformanceScore, &v.RiskScore, &v.RiskLevel,
		&v.CreatedAt, &v.UpdatedAt,
	)
	return v, err
}

func (r *repository) GetPurchaseRequestByID(ctx context.Context, id uuid.UUID) (db.PurchaseRequest, error) {
	return r.queries.GetPurchaseRequestByID(ctx, id)
}

func (r *repository) ListPRLineItems(ctx context.Context, prID uuid.UUID) ([]db.PrLineItem, error) {
	return r.queries.ListPRLineItems(ctx, prID)
}

func (r *repository) GetProjectByID(ctx context.Context, id uuid.UUID) (db.Project, error) {
	return r.queries.GetProjectByID(ctx, id)
}

func (r *repository) GetWBSByID(ctx context.Context, id uuid.UUID) (db.Wb, error) {
	return r.queries.GetWBSByID(ctx, id)
}

func (r *repository) GetCostCodeByID(ctx context.Context, id uuid.UUID) (db.CostCode, error) {
	return r.queries.GetCostCodeByID(ctx, id)
}

// --- Clarifications ---

func (r *repository) CreateClarification(ctx context.Context, rfqID, vendorID uuid.UUID, question string) (Clarification, error) {
	query := `
		INSERT INTO rfq_clarifications (id, rfq_id, vendor_id, question, visibility, created_at)
		VALUES (gen_random_uuid(), $1, $2, $3, 'private', NOW())
		RETURNING id, rfq_id, vendor_id, question, answer, visibility, answered_by, answered_at, created_at
	`
	row := r.dbtx.QueryRow(ctx, query, rfqID, vendorID, question)
	return scanClarification(row)
}

func (r *repository) AnswerClarification(ctx context.Context, id uuid.UUID, answer string, visibility string, answeredBy uuid.UUID) (Clarification, error) {
	query := `
		UPDATE rfq_clarifications SET answer = $2, visibility = $3, answered_by = $4, answered_at = NOW()
		WHERE id = $1
		RETURNING id, rfq_id, vendor_id, question, answer, visibility, answered_by, answered_at, created_at
	`
	row := r.dbtx.QueryRow(ctx, query, id, answer, visibility, answeredBy)
	return scanClarification(row)
}

func (r *repository) ListClarifications(ctx context.Context, rfqID uuid.UUID) ([]Clarification, error) {
	query := `
		SELECT id, rfq_id, vendor_id, question, answer, visibility, answered_by, answered_at, created_at
		FROM rfq_clarifications WHERE rfq_id = $1 ORDER BY created_at
	`
	rows, err := r.dbtx.Query(ctx, query, rfqID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clarifications []Clarification
	for rows.Next() {
		c, err := scanClarificationRow(rows)
		if err != nil {
			return nil, err
		}
		clarifications = append(clarifications, c)
	}
	return clarifications, rows.Err()
}

// --- Addendums ---

func (r *repository) CreateAddendum(ctx context.Context, rfqID uuid.UUID, title, content string, extendDeadline *time.Time, issuedBy uuid.UUID) (Addendum, error) {
	var extDeadline pgtype.Timestamptz
	if extendDeadline != nil {
		extDeadline = pgtype.Timestamptz{Time: *extendDeadline, Valid: true}
	}

	query := `
		INSERT INTO rfq_addendums (id, rfq_id, title, content, extend_deadline, issued_by, created_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, NOW())
		RETURNING id, rfq_id, title, content, extend_deadline, issued_by, created_at
	`
	row := r.dbtx.QueryRow(ctx, query, rfqID, title, content, extDeadline, issuedBy)
	return scanAddendum(row)
}

func (r *repository) ListAddendums(ctx context.Context, rfqID uuid.UUID) ([]Addendum, error) {
	query := `
		SELECT id, rfq_id, title, content, extend_deadline, issued_by, created_at
		FROM rfq_addendums WHERE rfq_id = $1 ORDER BY created_at
	`
	rows, err := r.dbtx.Query(ctx, query, rfqID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addendums []Addendum
	for rows.Next() {
		var a Addendum
		var extDeadline pgtype.Timestamptz
		if err := rows.Scan(&a.ID, &a.RfqID, &a.Title, &a.Content, &extDeadline, &a.IssuedBy, &a.CreatedAt); err != nil {
			return nil, err
		}
		if extDeadline.Valid {
			a.ExtendDeadline = &extDeadline.Time
		}
		addendums = append(addendums, a)
	}
	return addendums, rows.Err()
}

// --- Route Override ---

func (r *repository) CreateRouteOverride(ctx context.Context, rfqID uuid.UUID, originalRoute, newRoute, justification string, requestedBy uuid.UUID) (RouteOverride, error) {
	query := `
		INSERT INTO rfq_route_overrides (id, rfq_id, original_route, new_route, justification, status, requested_by, created_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, 'pending', $5, NOW())
		RETURNING id, rfq_id, original_route, new_route, justification, status, requested_by, approved_by, approved_at, created_at
	`
	row := r.dbtx.QueryRow(ctx, query, rfqID, originalRoute, newRoute, justification, requestedBy)
	return scanRouteOverride(row)
}

func (r *repository) ApproveRouteOverride(ctx context.Context, id uuid.UUID, approvedBy uuid.UUID) error {
	query := `UPDATE rfq_route_overrides SET status = 'approved', approved_by = $2, approved_at = NOW() WHERE id = $1`
	_, err := r.dbtx.Exec(ctx, query, id, approvedBy)
	return err
}

func (r *repository) GetPendingRouteOverride(ctx context.Context, rfqID uuid.UUID) (*RouteOverride, error) {
	query := `
		SELECT id, rfq_id, original_route, new_route, justification, status, requested_by, approved_by, approved_at, created_at
		FROM rfq_route_overrides WHERE rfq_id = $1 AND status = 'pending' LIMIT 1
	`
	row := r.dbtx.QueryRow(ctx, query, rfqID)
	ro, err := scanRouteOverride(row)
	if err != nil {
		return nil, err
	}
	return &ro, nil
}

// --- Fewer Vendors Override ---

func (r *repository) CreateFewerVendorsOverride(ctx context.Context, rfqID uuid.UUID, justification string, requestedBy uuid.UUID) (FewerVendorsOverride, error) {
	query := `
		INSERT INTO rfq_fewer_vendors_overrides (id, rfq_id, justification, status, requested_by, created_at)
		VALUES (gen_random_uuid(), $1, $2, 'pending', $3, NOW())
		RETURNING id, rfq_id, justification, status, requested_by, approved_by, approved_at, created_at
	`
	row := r.dbtx.QueryRow(ctx, query, rfqID, justification, requestedBy)
	return scanFewerVendorsOverride(row)
}

func (r *repository) ApproveFewerVendorsOverride(ctx context.Context, id uuid.UUID, approvedBy uuid.UUID) error {
	query := `UPDATE rfq_fewer_vendors_overrides SET status = 'approved', approved_by = $2, approved_at = NOW() WHERE id = $1`
	_, err := r.dbtx.Exec(ctx, query, id, approvedBy)
	return err
}

func (r *repository) GetPendingFewerVendorsOverride(ctx context.Context, rfqID uuid.UUID) (*FewerVendorsOverride, error) {
	query := `
		SELECT id, rfq_id, justification, status, requested_by, approved_by, approved_at, created_at
		FROM rfq_fewer_vendors_overrides WHERE rfq_id = $1 AND status = 'pending' LIMIT 1
	`
	row := r.dbtx.QueryRow(ctx, query, rfqID)
	fvo, err := scanFewerVendorsOverride(row)
	if err != nil {
		return nil, err
	}
	return &fvo, nil
}

// --- Scan helpers ---

type scannable interface {
	Scan(dest ...interface{}) error
}

func scanClarification(row scannable) (Clarification, error) {
	var c Clarification
	var answer pgtype.Text
	var answeredBy pgtype.UUID
	var answeredAt pgtype.Timestamptz

	err := row.Scan(&c.ID, &c.RfqID, &c.VendorID, &c.Question, &answer, &c.Visibility, &answeredBy, &answeredAt, &c.CreatedAt)
	if err != nil {
		return c, err
	}
	if answer.Valid {
		c.Answer = &answer.String
	}
	if answeredBy.Valid {
		id := uuid.UUID(answeredBy.Bytes)
		c.AnsweredBy = &id
	}
	if answeredAt.Valid {
		c.AnsweredAt = &answeredAt.Time
	}
	return c, nil
}

func scanClarificationRow(rows interface {
	Scan(dest ...interface{}) error
}) (Clarification, error) {
	return scanClarification(rows)
}

func scanAddendum(row scannable) (Addendum, error) {
	var a Addendum
	var extDeadline pgtype.Timestamptz
	err := row.Scan(&a.ID, &a.RfqID, &a.Title, &a.Content, &extDeadline, &a.IssuedBy, &a.CreatedAt)
	if err != nil {
		return a, err
	}
	if extDeadline.Valid {
		a.ExtendDeadline = &extDeadline.Time
	}
	return a, nil
}

func scanRouteOverride(row scannable) (RouteOverride, error) {
	var ro RouteOverride
	var approvedBy pgtype.UUID
	var approvedAt pgtype.Timestamptz

	err := row.Scan(&ro.ID, &ro.RfqID, &ro.OriginalRoute, &ro.NewRoute, &ro.Justification, &ro.Status, &ro.RequestedBy, &approvedBy, &approvedAt, &ro.CreatedAt)
	if err != nil {
		return ro, err
	}
	if approvedBy.Valid {
		id := uuid.UUID(approvedBy.Bytes)
		ro.ApprovedBy = &id
	}
	if approvedAt.Valid {
		ro.ApprovedAt = &approvedAt.Time
	}
	return ro, nil
}

func scanFewerVendorsOverride(row scannable) (FewerVendorsOverride, error) {
	var fvo FewerVendorsOverride
	var approvedBy pgtype.UUID
	var approvedAt pgtype.Timestamptz

	err := row.Scan(&fvo.ID, &fvo.RfqID, &fvo.Justification, &fvo.Status, &fvo.RequestedBy, &approvedBy, &approvedAt, &fvo.CreatedAt)
	if err != nil {
		return fvo, err
	}
	if approvedBy.Valid {
		id := uuid.UUID(approvedBy.Bytes)
		fvo.ApprovedBy = &id
	}
	if approvedAt.Valid {
		fvo.ApprovedAt = &approvedAt.Time
	}
	return fvo, nil
}

// Helper to convert float64 to pgtype.Numeric
func float64ToNumeric(f float64) pgtype.Numeric {
	n := pgtype.Numeric{}
	_ = n.Scan(fmt.Sprintf("%.2f", f))
	return n
}
