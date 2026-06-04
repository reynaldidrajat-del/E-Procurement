package sourcing

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type templateRecord struct {
	ID                      uuid.UUID
	Code                    string
	Name                    string
	ProcurementRoute        string
	Description             *string
	DefaultTechnicalWeight  int32
	DefaultCommercialWeight int32
	SealedBiddingDefault    bool
	CreatedAt               time.Time
}

type eventRecord struct {
	ID                 uuid.UUID
	RFQID              uuid.UUID
	TemplateID         *uuid.UUID
	Title              string
	Stage              string
	OpportunitySummary *string
	EventType          string
	SealedBidding      bool
	LateBidPolicy      string
	Status             string
	CreatedBy          *uuid.UUID
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type teamMemberRecord struct {
	ID              uuid.UUID
	SourcingEventID uuid.UUID
	UserID          uuid.UUID
	Role            string
	CommitteeRole   *string
	CreatedAt       time.Time
}

type criteriaRecord struct {
	ID              uuid.UUID
	SourcingEventID uuid.UUID
	CriteriaType    string
	Name            string
	Weight          float64
	PassFail        bool
	MinimumScore    *float64
	SortOrder       int32
	CreatedAt       time.Time
}

type assignmentRecord struct {
	ID              uuid.UUID
	SourcingEventID uuid.UUID
	EvaluatorID     uuid.UUID
	EvalType        string
	AssignedBy      uuid.UUID
	AssignedAt      time.Time
}

type conflictRecord struct {
	ID              uuid.UUID
	SourcingEventID uuid.UUID
	EvaluatorID     uuid.UUID
	HasConflict     bool
	Declaration     string
	DeclaredAt      time.Time
}

type bidOpeningRecord struct {
	ID              uuid.UUID
	SourcingEventID uuid.UUID
	OpenedBy        uuid.UUID
	OpenedAt        time.Time
	Minutes         string
	BidCount        int32
	AuditHash       string
}

type negotiationRoundRecord struct {
	ID              uuid.UUID
	SourcingEventID uuid.UUID
	RoundNumber     int32
	RoundType       string
	Status          string
	Instructions    string
	DueAt           *time.Time
	CreatedBy       *uuid.UUID
	CreatedAt       time.Time
}

type awardRecommendationRecord struct {
	ID                  uuid.UUID
	SourcingEventID     uuid.UUID
	Scenario            string
	RecommendedVendorID *uuid.UUID
	Recommendation      map[string]interface{}
	Status              string
	CreatedBy           *uuid.UUID
	CreatedAt           time.Time
}

type bidSummary struct {
	BidID      uuid.UUID
	VendorID   uuid.UUID
	TotalPrice *float64
}

type Repository interface {
	ListTemplates(ctx context.Context) ([]templateRecord, error)
	CreateEvent(ctx context.Context, record eventRecord) (*eventRecord, error)
	GetEvent(ctx context.Context, eventID uuid.UUID) (*eventRecord, error)
	ListEvents(ctx context.Context, stage string) ([]eventRecord, error)
	UpdateStage(ctx context.Context, eventID uuid.UUID, stage string) (*eventRecord, error)
	AddTeamMember(ctx context.Context, record teamMemberRecord) (*teamMemberRecord, error)
	ListTeamMembers(ctx context.Context, eventID uuid.UUID) ([]teamMemberRecord, error)
	AddCriteria(ctx context.Context, record criteriaRecord) (*criteriaRecord, error)
	ListCriteria(ctx context.Context, eventID uuid.UUID) ([]criteriaRecord, error)
	AssignEvaluator(ctx context.Context, record assignmentRecord) (*assignmentRecord, error)
	DeclareConflict(ctx context.Context, record conflictRecord) (*conflictRecord, error)
	OpenBids(ctx context.Context, record bidOpeningRecord) (*bidOpeningRecord, error)
	CountSubmittedBids(ctx context.Context, rfqID uuid.UUID) (int32, error)
	ListSubmittedBids(ctx context.Context, rfqID uuid.UUID) ([]bidSummary, error)
	NextRoundNumber(ctx context.Context, eventID uuid.UUID) (int32, error)
	CreateNegotiationRound(ctx context.Context, record negotiationRoundRecord) (*negotiationRoundRecord, error)
	CreateAwardRecommendation(ctx context.Context, record awardRecommendationRecord) (*awardRecommendationRecord, error)
	CountEventsByStage(ctx context.Context) (map[string]int, error)
	CountOpenNegotiationRounds(ctx context.Context) (int, error)
	CountPendingAwards(ctx context.Context) (int, error)
}

type repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) Repository { return &repository{db: db} }

func (r *repository) ListTemplates(ctx context.Context) ([]templateRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, code, name, procurement_route, description, default_technical_weight, default_commercial_weight, sealed_bidding_default, created_at FROM sourcing_event_templates ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]templateRecord, 0)
	for rows.Next() {
		rec, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *rec)
	}
	return result, rows.Err()
}

func (r *repository) CreateEvent(ctx context.Context, record eventRecord) (*eventRecord, error) {
	row := r.db.QueryRow(ctx, `INSERT INTO sourcing_events (rfq_id, template_id, title, stage, opportunity_summary, event_type, sealed_bidding, late_bid_policy, status, created_by) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id, rfq_id, template_id, title, stage, opportunity_summary, event_type, sealed_bidding, late_bid_policy, status, created_by, created_at, updated_at`,
		record.RFQID, pgUUID(record.TemplateID), record.Title, record.Stage, text(record.OpportunitySummary), record.EventType, record.SealedBidding, record.LateBidPolicy, record.Status, pgUUID(record.CreatedBy))
	return scanEvent(row)
}

func (r *repository) GetEvent(ctx context.Context, eventID uuid.UUID) (*eventRecord, error) {
	return scanEvent(r.db.QueryRow(ctx, `SELECT id, rfq_id, template_id, title, stage, opportunity_summary, event_type, sealed_bidding, late_bid_policy, status, created_by, created_at, updated_at FROM sourcing_events WHERE id=$1`, eventID))
}

func (r *repository) ListEvents(ctx context.Context, stage string) ([]eventRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, rfq_id, template_id, title, stage, opportunity_summary, event_type, sealed_bidding, late_bid_policy, status, created_by, created_at, updated_at FROM sourcing_events WHERE ($1='' OR stage=$1) ORDER BY updated_at DESC`, stage)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]eventRecord, 0)
	for rows.Next() {
		rec, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *rec)
	}
	return result, rows.Err()
}

func (r *repository) UpdateStage(ctx context.Context, eventID uuid.UUID, stage string) (*eventRecord, error) {
	return scanEvent(r.db.QueryRow(ctx, `UPDATE sourcing_events SET stage=$2, status=CASE WHEN $2='completed' THEN 'completed' ELSE status END, updated_at=NOW() WHERE id=$1 RETURNING id, rfq_id, template_id, title, stage, opportunity_summary, event_type, sealed_bidding, late_bid_policy, status, created_by, created_at, updated_at`, eventID, stage))
}

func (r *repository) AddTeamMember(ctx context.Context, record teamMemberRecord) (*teamMemberRecord, error) {
	return scanTeamMember(r.db.QueryRow(ctx, `INSERT INTO sourcing_event_team_members (sourcing_event_id,user_id,role,committee_role) VALUES ($1,$2,$3,$4) ON CONFLICT (sourcing_event_id,user_id,role) DO UPDATE SET committee_role=EXCLUDED.committee_role RETURNING id,sourcing_event_id,user_id,role,committee_role,created_at`, record.SourcingEventID, record.UserID, record.Role, text(record.CommitteeRole)))
}

func (r *repository) ListTeamMembers(ctx context.Context, eventID uuid.UUID) ([]teamMemberRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id,sourcing_event_id,user_id,role,committee_role,created_at FROM sourcing_event_team_members WHERE sourcing_event_id=$1 ORDER BY created_at`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]teamMemberRecord, 0)
	for rows.Next() {
		rec, err := scanTeamMember(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *rec)
	}
	return result, rows.Err()
}

func (r *repository) AddCriteria(ctx context.Context, record criteriaRecord) (*criteriaRecord, error) {
	return scanCriteria(r.db.QueryRow(ctx, `INSERT INTO sourcing_criteria (sourcing_event_id,criteria_type,name,weight,pass_fail,minimum_score,sort_order) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id,sourcing_event_id,criteria_type,name,weight,pass_fail,minimum_score,sort_order,created_at`, record.SourcingEventID, record.CriteriaType, record.Name, numeric(record.Weight), record.PassFail, numericPtrValue(record.MinimumScore), record.SortOrder))
}

func (r *repository) ListCriteria(ctx context.Context, eventID uuid.UUID) ([]criteriaRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id,sourcing_event_id,criteria_type,name,weight,pass_fail,minimum_score,sort_order,created_at FROM sourcing_criteria WHERE sourcing_event_id=$1 ORDER BY criteria_type, sort_order, name`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]criteriaRecord, 0)
	for rows.Next() {
		rec, err := scanCriteria(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *rec)
	}
	return result, rows.Err()
}

func (r *repository) AssignEvaluator(ctx context.Context, record assignmentRecord) (*assignmentRecord, error) {
	return scanAssignment(r.db.QueryRow(ctx, `INSERT INTO sourcing_evaluator_assignments (sourcing_event_id,evaluator_id,eval_type,assigned_by) VALUES ($1,$2,$3,$4) ON CONFLICT (sourcing_event_id,evaluator_id,eval_type) DO UPDATE SET assigned_by=EXCLUDED.assigned_by, assigned_at=NOW() RETURNING id,sourcing_event_id,evaluator_id,eval_type,assigned_by,assigned_at`, record.SourcingEventID, record.EvaluatorID, record.EvalType, record.AssignedBy))
}

func (r *repository) DeclareConflict(ctx context.Context, record conflictRecord) (*conflictRecord, error) {
	return scanConflict(r.db.QueryRow(ctx, `INSERT INTO sourcing_conflict_declarations (sourcing_event_id,evaluator_id,has_conflict,declaration) VALUES ($1,$2,$3,$4) ON CONFLICT (sourcing_event_id,evaluator_id) DO UPDATE SET has_conflict=EXCLUDED.has_conflict, declaration=EXCLUDED.declaration, declared_at=NOW() RETURNING id,sourcing_event_id,evaluator_id,has_conflict,declaration,declared_at`, record.SourcingEventID, record.EvaluatorID, record.HasConflict, record.Declaration))
}

func (r *repository) OpenBids(ctx context.Context, record bidOpeningRecord) (*bidOpeningRecord, error) {
	return scanBidOpening(r.db.QueryRow(ctx, `INSERT INTO sourcing_bid_openings (sourcing_event_id,opened_by,minutes,bid_count,audit_hash) VALUES ($1,$2,$3,$4,$5) ON CONFLICT (sourcing_event_id) DO UPDATE SET minutes=EXCLUDED.minutes, bid_count=EXCLUDED.bid_count, audit_hash=EXCLUDED.audit_hash RETURNING id,sourcing_event_id,opened_by,opened_at,minutes,bid_count,audit_hash`, record.SourcingEventID, record.OpenedBy, record.Minutes, record.BidCount, record.AuditHash))
}

func (r *repository) CountSubmittedBids(ctx context.Context, rfqID uuid.UUID) (int32, error) {
	var count int32
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM bids WHERE rfq_id=$1 AND status IN ('submitted','locked')`, rfqID).Scan(&count)
	return count, err
}

func (r *repository) ListSubmittedBids(ctx context.Context, rfqID uuid.UUID) ([]bidSummary, error) {
	rows, err := r.db.Query(ctx, `SELECT id, vendor_id, total_price FROM bids WHERE rfq_id=$1 AND status IN ('submitted','locked') ORDER BY submitted_at`, rfqID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]bidSummary, 0)
	for rows.Next() {
		var rec bidSummary
		var price pgtype.Numeric
		if err := rows.Scan(&rec.BidID, &rec.VendorID, &price); err != nil {
			return nil, err
		}
		rec.TotalPrice = numericFloatPtr(price)
		result = append(result, rec)
	}
	return result, rows.Err()
}

func (r *repository) NextRoundNumber(ctx context.Context, eventID uuid.UUID) (int32, error) {
	var next int32
	err := r.db.QueryRow(ctx, `SELECT COALESCE(MAX(round_number),0)+1 FROM sourcing_negotiation_rounds WHERE sourcing_event_id=$1`, eventID).Scan(&next)
	return next, err
}

func (r *repository) CreateNegotiationRound(ctx context.Context, record negotiationRoundRecord) (*negotiationRoundRecord, error) {
	return scanNegotiationRound(r.db.QueryRow(ctx, `INSERT INTO sourcing_negotiation_rounds (sourcing_event_id,round_number,round_type,status,instructions,due_at,created_by) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id,sourcing_event_id,round_number,round_type,status,instructions,due_at,created_by,created_at`, record.SourcingEventID, record.RoundNumber, record.RoundType, record.Status, record.Instructions, timestamptz(record.DueAt), pgUUID(record.CreatedBy)))
}

func (r *repository) CreateAwardRecommendation(ctx context.Context, record awardRecommendationRecord) (*awardRecommendationRecord, error) {
	raw, _ := json.Marshal(record.Recommendation)
	return scanAwardRecommendation(r.db.QueryRow(ctx, `INSERT INTO sourcing_award_recommendations (sourcing_event_id,scenario,recommended_vendor_id,recommendation,status,created_by) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id,sourcing_event_id,scenario,recommended_vendor_id,recommendation,status,created_by,created_at`, record.SourcingEventID, record.Scenario, pgUUID(record.RecommendedVendorID), raw, record.Status, pgUUID(record.CreatedBy)))
}

func (r *repository) CountEventsByStage(ctx context.Context) (map[string]int, error) {
	rows, err := r.db.Query(ctx, `SELECT stage, COUNT(*) FROM sourcing_events GROUP BY stage`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]int{}
	for rows.Next() {
		var stage string
		var count int
		if err := rows.Scan(&stage, &count); err != nil {
			return nil, err
		}
		result[stage] = count
	}
	return result, rows.Err()
}
func (r *repository) CountOpenNegotiationRounds(ctx context.Context) (int, error) {
	var c int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM sourcing_negotiation_rounds WHERE status='open'`).Scan(&c)
	return c, err
}
func (r *repository) CountPendingAwards(ctx context.Context) (int, error) {
	var c int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM sourcing_award_recommendations WHERE status='draft'`).Scan(&c)
	return c, err
}

type scanner interface {
	Scan(dest ...interface{}) error
}

func scanTemplate(row scanner) (*templateRecord, error) {
	var r templateRecord
	var d pgtype.Text
	err := row.Scan(&r.ID, &r.Code, &r.Name, &r.ProcurementRoute, &d, &r.DefaultTechnicalWeight, &r.DefaultCommercialWeight, &r.SealedBiddingDefault, &r.CreatedAt)
	r.Description = textPtr(d)
	return &r, err
}
func scanEvent(row scanner) (*eventRecord, error) {
	var r eventRecord
	var tid, cb pgtype.UUID
	var sum pgtype.Text
	err := row.Scan(&r.ID, &r.RFQID, &tid, &r.Title, &r.Stage, &sum, &r.EventType, &r.SealedBidding, &r.LateBidPolicy, &r.Status, &cb, &r.CreatedAt, &r.UpdatedAt)
	r.TemplateID = uuidPtr(tid)
	r.OpportunitySummary = textPtr(sum)
	r.CreatedBy = uuidPtr(cb)
	return &r, err
}
func scanTeamMember(row scanner) (*teamMemberRecord, error) {
	var r teamMemberRecord
	var cr pgtype.Text
	err := row.Scan(&r.ID, &r.SourcingEventID, &r.UserID, &r.Role, &cr, &r.CreatedAt)
	r.CommitteeRole = textPtr(cr)
	return &r, err
}
func scanCriteria(row scanner) (*criteriaRecord, error) {
	var r criteriaRecord
	var w, min pgtype.Numeric
	err := row.Scan(&r.ID, &r.SourcingEventID, &r.CriteriaType, &r.Name, &w, &r.PassFail, &min, &r.SortOrder, &r.CreatedAt)
	r.Weight = numericFloat(w)
	r.MinimumScore = numericFloatPtr(min)
	return &r, err
}
func scanAssignment(row scanner) (*assignmentRecord, error) {
	var r assignmentRecord
	return &r, row.Scan(&r.ID, &r.SourcingEventID, &r.EvaluatorID, &r.EvalType, &r.AssignedBy, &r.AssignedAt)
}
func scanConflict(row scanner) (*conflictRecord, error) {
	var r conflictRecord
	return &r, row.Scan(&r.ID, &r.SourcingEventID, &r.EvaluatorID, &r.HasConflict, &r.Declaration, &r.DeclaredAt)
}
func scanBidOpening(row scanner) (*bidOpeningRecord, error) {
	var r bidOpeningRecord
	return &r, row.Scan(&r.ID, &r.SourcingEventID, &r.OpenedBy, &r.OpenedAt, &r.Minutes, &r.BidCount, &r.AuditHash)
}
func scanNegotiationRound(row scanner) (*negotiationRoundRecord, error) {
	var r negotiationRoundRecord
	var due pgtype.Timestamptz
	var cb pgtype.UUID
	err := row.Scan(&r.ID, &r.SourcingEventID, &r.RoundNumber, &r.RoundType, &r.Status, &r.Instructions, &due, &cb, &r.CreatedAt)
	if due.Valid {
		r.DueAt = &due.Time
	}
	r.CreatedBy = uuidPtr(cb)
	return &r, err
}
func scanAwardRecommendation(row scanner) (*awardRecommendationRecord, error) {
	var r awardRecommendationRecord
	var vid, cb pgtype.UUID
	var raw []byte
	err := row.Scan(&r.ID, &r.SourcingEventID, &r.Scenario, &vid, &raw, &r.Status, &cb, &r.CreatedAt)
	r.RecommendedVendorID = uuidPtr(vid)
	r.CreatedBy = uuidPtr(cb)
	r.Recommendation = mapFromJSON(raw)
	return &r, err
}

func pgUUID(v *uuid.UUID) pgtype.UUID {
	if v == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *v, Valid: true}
}
func uuidPtr(v pgtype.UUID) *uuid.UUID {
	if !v.Valid {
		return nil
	}
	id := uuid.UUID(v.Bytes)
	return &id
}
func text(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *v, Valid: true}
}
func textPtr(v pgtype.Text) *string {
	if !v.Valid {
		return nil
	}
	return &v.String
}
func timestamptz(v *time.Time) pgtype.Timestamptz {
	if v == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *v, Valid: true}
}
func numeric(v float64) pgtype.Numeric {
	var n pgtype.Numeric
	_ = n.Scan(fmt.Sprintf("%.2f", v))
	return n
}
func numericPtrValue(v *float64) pgtype.Numeric {
	if v == nil {
		return pgtype.Numeric{}
	}
	return numeric(*v)
}
func numericFloat(v pgtype.Numeric) float64 {
	f, err := v.Float64Value()
	if err != nil || !f.Valid {
		return 0
	}
	return f.Float64
}
func numericFloatPtr(v pgtype.Numeric) *float64 {
	if !v.Valid {
		return nil
	}
	f := numericFloat(v)
	return &f
}
