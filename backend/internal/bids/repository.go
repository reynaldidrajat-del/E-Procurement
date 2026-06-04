package bids

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for the Bid service.
type Repository interface {
	// RFQ access
	GetRFQByID(ctx context.Context, id uuid.UUID) (db.Rfq, error)
	IsVendorInvited(ctx context.Context, rfqID, vendorID uuid.UUID) (bool, error)

	// Bid CRUD
	CreateBid(ctx context.Context, arg db.CreateBidParams) (db.Bid, error)
	GetBidByID(ctx context.Context, id uuid.UUID) (db.Bid, error)
	UpdateBid(ctx context.Context, arg db.UpdateBidParams) (db.Bid, error)
	SubmitBid(ctx context.Context, arg db.SubmitBidParams) error
	WithdrawBid(ctx context.Context, id uuid.UUID) error
	LockBidsByRFQ(ctx context.Context, rfqID uuid.UUID) error
	ListBidsByRFQ(ctx context.Context, rfqID uuid.UUID) ([]db.Bid, error)
	GetNextBidSequence(ctx context.Context, year string) (int64, error)

	// Bid Items
	CreateBidItem(ctx context.Context, arg db.CreateBidItemParams) (db.BidItem, error)
	ListBidItems(ctx context.Context, bidID uuid.UUID) ([]db.BidItem, error)
	DeleteBidItemsByBid(ctx context.Context, bidID uuid.UUID) error

	// Bid Revisions
	CreateBidRevision(ctx context.Context, arg db.CreateBidRevisionParams) (db.BidRevision, error)
	ListBidRevisions(ctx context.Context, bidID uuid.UUID) ([]db.BidRevision, error)

	// Bid Clarifications
	CreateBidClarification(ctx context.Context, bidID, askedBy uuid.UUID, question, response string) (BidClarification, error)
	ListBidClarifications(ctx context.Context, bidID uuid.UUID) ([]BidClarification, error)
}

// repository implements Repository using sqlc queries and raw SQL.
type repository struct {
	queries *db.Queries
	dbtx    db.DBTX
}

// NewRepository creates a new Bid repository.
func NewRepository(queries *db.Queries, dbtx db.DBTX) Repository {
	return &repository{queries: queries, dbtx: dbtx}
}

func (r *repository) GetRFQByID(ctx context.Context, id uuid.UUID) (db.Rfq, error) {
	return r.queries.GetRFQByID(ctx, id)
}

func (r *repository) IsVendorInvited(ctx context.Context, rfqID, vendorID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM rfq_vendors WHERE rfq_id = $1 AND vendor_id = $2)`
	row := r.dbtx.QueryRow(ctx, query, rfqID, vendorID)
	var exists bool
	err := row.Scan(&exists)
	return exists, err
}

func (r *repository) CreateBid(ctx context.Context, arg db.CreateBidParams) (db.Bid, error) {
	return r.queries.CreateBid(ctx, arg)
}

func (r *repository) GetBidByID(ctx context.Context, id uuid.UUID) (db.Bid, error) {
	return r.queries.GetBidByID(ctx, id)
}

func (r *repository) UpdateBid(ctx context.Context, arg db.UpdateBidParams) (db.Bid, error) {
	return r.queries.UpdateBid(ctx, arg)
}

func (r *repository) SubmitBid(ctx context.Context, arg db.SubmitBidParams) error {
	return r.queries.SubmitBid(ctx, arg)
}

func (r *repository) WithdrawBid(ctx context.Context, id uuid.UUID) error {
	return r.queries.WithdrawBid(ctx, id)
}

func (r *repository) LockBidsByRFQ(ctx context.Context, rfqID uuid.UUID) error {
	return r.queries.LockBidsByRFQ(ctx, rfqID)
}

func (r *repository) ListBidsByRFQ(ctx context.Context, rfqID uuid.UUID) ([]db.Bid, error) {
	return r.queries.ListBidsByRFQ(ctx, rfqID)
}

func (r *repository) GetNextBidSequence(ctx context.Context, year string) (int64, error) {
	query := `SELECT COALESCE(MAX(CAST(SUBSTRING(submission_reference FROM '^BID-[0-9]{4}-([0-9]+)$') AS INTEGER)), 0) + 1 FROM bids WHERE submission_reference LIKE 'BID-' || $1 || '-%'`
	row := r.dbtx.QueryRow(ctx, query, year)
	var seq int64
	err := row.Scan(&seq)
	return seq, err
}

func (r *repository) CreateBidItem(ctx context.Context, arg db.CreateBidItemParams) (db.BidItem, error) {
	return r.queries.CreateBidItem(ctx, arg)
}

func (r *repository) ListBidItems(ctx context.Context, bidID uuid.UUID) ([]db.BidItem, error) {
	return r.queries.ListBidItems(ctx, bidID)
}

func (r *repository) DeleteBidItemsByBid(ctx context.Context, bidID uuid.UUID) error {
	return r.queries.DeleteBidItemsByBid(ctx, bidID)
}

func (r *repository) CreateBidRevision(ctx context.Context, arg db.CreateBidRevisionParams) (db.BidRevision, error) {
	return r.queries.CreateBidRevision(ctx, arg)
}

func (r *repository) ListBidRevisions(ctx context.Context, bidID uuid.UUID) ([]db.BidRevision, error) {
	return r.queries.ListBidRevisions(ctx, bidID)
}

// --- Bid Clarifications (raw SQL) ---

func (r *repository) CreateBidClarification(ctx context.Context, bidID, askedBy uuid.UUID, question, response string) (BidClarification, error) {
	var respText pgtype.Text
	if response != "" {
		respText = pgtype.Text{String: response, Valid: true}
	}

	query := `
INSERT INTO bid_clarifications (id, bid_id, question, response, asked_by, asked_at)
VALUES (gen_random_uuid(), $1, $2, $3, $4, NOW())
RETURNING id, bid_id, question, response, asked_by, asked_at, responded_by, responded_at
`
	row := r.dbtx.QueryRow(ctx, query, bidID, question, respText, askedBy)
	return scanBidClarification(row)
}

func (r *repository) ListBidClarifications(ctx context.Context, bidID uuid.UUID) ([]BidClarification, error) {
	query := `
SELECT id, bid_id, question, response, asked_by, asked_at, responded_by, responded_at
FROM bid_clarifications WHERE bid_id = $1 ORDER BY asked_at
`
	rows, err := r.dbtx.Query(ctx, query, bidID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clarifications []BidClarification
	for rows.Next() {
		c, err := scanBidClarificationRow(rows)
		if err != nil {
			return nil, err
		}
		clarifications = append(clarifications, c)
	}
	return clarifications, rows.Err()
}

// --- Scan helpers ---

type scannable interface {
	Scan(dest ...interface{}) error
}

func scanBidClarification(row scannable) (BidClarification, error) {
	var c BidClarification
	var response pgtype.Text
	var respondedBy pgtype.UUID
	var respondedAt pgtype.Timestamptz

	err := row.Scan(&c.ID, &c.BidID, &c.Question, &response, &c.AskedBy, &c.AskedAt, &respondedBy, &respondedAt)
	if err != nil {
		return c, err
	}
	if response.Valid {
		c.Response = &response.String
	}
	if respondedBy.Valid {
		id := uuid.UUID(respondedBy.Bytes)
		c.RespondedBy = &id
	}
	if respondedAt.Valid {
		c.RespondedAt = &respondedAt.Time
	}
	return c, nil
}

func scanBidClarificationRow(rows interface {
	Scan(dest ...interface{}) error
}) (BidClarification, error) {
	return scanBidClarification(rows)
}

// Ensure unused imports are used
var _ = fmt.Sprintf
var _ = time.Now
