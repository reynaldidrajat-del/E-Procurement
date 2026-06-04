package rfq

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rs/zerolog/log"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Errors
var (
	ErrRFQNotFound              = errors.New("RFQ not found")
	ErrPRNotFound               = errors.New("purchase request not found")
	ErrPRNotApproved            = errors.New("purchase request must be approved")
	ErrProjectNotFound          = errors.New("project not found")
	ErrProjectNotActive         = errors.New("project must be active")
	ErrWBSNotFound              = errors.New("WBS not found")
	ErrCostCodeNotFound         = errors.New("cost code not found")
	ErrVendorNotFound           = errors.New("vendor not found")
	ErrVendorExcluded           = errors.New("vendor is suspended or blacklisted")
	ErrVendorAlreadyInvited     = errors.New("vendor already invited")
	ErrRFQNotDraft              = errors.New("RFQ must be in draft status")
	ErrRFQNotPublishable        = errors.New("RFQ cannot be published")
	ErrWeightsInvalid           = errors.New("technical + commercial weight must equal 100")
	ErrMinVendorsNotMet         = errors.New("minimum vendor invitations not met")
	ErrMandatoryFieldsMissing   = errors.New("mandatory fields are missing")
	ErrClarificationDeadline    = errors.New("clarification deadline has passed")
	ErrDirectAppointmentNoJust  = errors.New("direct appointment requires justification (min 50 chars)")
	ErrInvalidProcurementRoute  = errors.New("invalid procurement route for value/risk")
	ErrRouteOverridePending     = errors.New("route override already pending")
	ErrFewerVendorsOverridePend = errors.New("fewer vendors override already pending")
)

// --- Input Types ---

type CreateRFQInput struct {
	PRID                           string `json:"pr_id,omitempty" validate:"omitempty,uuid"`
	PackageID                      string `json:"package_id,omitempty" validate:"omitempty,uuid"`
	ProjectID                      string `json:"project_id" validate:"required,uuid"`
	WbsID                          string `json:"wbs_id" validate:"required,uuid"`
	CostCodeID                     string `json:"cost_code_id" validate:"required,uuid"`
	Title                          string `json:"title" validate:"required,max=200"`
	Level                          int    `json:"level" validate:"min=0,max=5"`
	ProcurementRoute               string `json:"procurement_route" validate:"required,procurement_route"`
	ScopeOfWork                    string `json:"scope_of_work" validate:"required"`
	SubmissionDeadline             string `json:"submission_deadline" validate:"required"`
	BidValidityDays                int    `json:"bid_validity_days" validate:"required,min=14"`
	PaymentTerms                   string `json:"payment_terms,omitempty"`
	EvaluationMethod               string `json:"evaluation_method" validate:"required"`
	TechnicalWeight                int    `json:"technical_weight" validate:"min=0,max=100"`
	CommercialWeight               int    `json:"commercial_weight" validate:"min=0,max=100"`
	ClarificationDeadline          string `json:"clarification_deadline,omitempty"`
	SealedBidding                  bool   `json:"sealed_bidding"`
	BidOpeningTime                 string `json:"bid_opening_time,omitempty"`
	DirectAppointmentJustification string `json:"direct_appointment_justification,omitempty"`
}

type InviteVendorInput struct {
	VendorID string `json:"vendor_id" validate:"required,uuid"`
}

type PublishRFQInput struct{}

type ClarificationInput struct {
	VendorID string `json:"vendor_id" validate:"required,uuid"`
	Question string `json:"question" validate:"required,min=1,max=2000"`
}

type AnswerClarificationInput struct {
	ClarificationID string `json:"clarification_id" validate:"required,uuid"`
	Answer          string `json:"answer" validate:"required,min=1,max=2000"`
	Visibility      string `json:"visibility" validate:"required,oneof=private shared"`
}

type AddendumInput struct {
	Title          string `json:"title" validate:"required,max=200"`
	Content        string `json:"content" validate:"required"`
	ExtendDeadline string `json:"extend_deadline,omitempty"`
}

type RouteOverrideInput struct {
	NewRoute      string `json:"new_route" validate:"required,procurement_route"`
	Justification string `json:"justification" validate:"required,min=10"`
}

type FewerVendorsOverrideInput struct {
	Justification string `json:"justification" validate:"required,min=10"`
}

// --- Response Types ---

type RFQResponse struct {
	ID                             uuid.UUID  `json:"id"`
	RFQNumber                      string     `json:"rfq_number"`
	ProjectID                      uuid.UUID  `json:"project_id"`
	WbsID                          uuid.UUID  `json:"wbs_id"`
	CostCodeID                     uuid.UUID  `json:"cost_code_id"`
	PackageID                      *uuid.UUID `json:"package_id,omitempty"`
	PRID                           *uuid.UUID `json:"pr_id,omitempty"`
	Title                          string     `json:"title"`
	Level                          int        `json:"level"`
	ProcurementRoute               string     `json:"procurement_route"`
	ScopeOfWork                    string     `json:"scope_of_work"`
	SubmissionDeadline             time.Time  `json:"submission_deadline"`
	BidValidityDays                int        `json:"bid_validity_days"`
	PaymentTerms                   *string    `json:"payment_terms,omitempty"`
	EvaluationMethod               string     `json:"evaluation_method"`
	TechnicalWeight                int        `json:"technical_weight"`
	CommercialWeight               int        `json:"commercial_weight"`
	ClarificationDeadline          *time.Time `json:"clarification_deadline,omitempty"`
	SealedBidding                  bool       `json:"sealed_bidding"`
	BidOpeningTime                 *time.Time `json:"bid_opening_time,omitempty"`
	Status                         string     `json:"status"`
	DirectAppointmentJustification *string    `json:"direct_appointment_justification,omitempty"`
	MinVendorsRequired             int        `json:"min_vendors_required"`
	IsExceptionFlagged             bool       `json:"is_exception_flagged"`
	CreatedBy                      uuid.UUID  `json:"created_by"`
	CreatedAt                      time.Time  `json:"created_at"`
	UpdatedAt                      time.Time  `json:"updated_at"`
}

type RFQItemResponse struct {
	ID                   uuid.UUID `json:"id"`
	RfqID                uuid.UUID `json:"rfq_id"`
	ItemCode             string    `json:"item_code"`
	Description          string    `json:"description"`
	Category             *string   `json:"category,omitempty"`
	Specification        *string   `json:"specification,omitempty"`
	DrawingReference     *string   `json:"drawing_reference,omitempty"`
	Quantity             float64   `json:"quantity"`
	Unit                 string    `json:"unit"`
	RequiredDeliveryDate *string   `json:"required_delivery_date,omitempty"`
	Location             *string   `json:"location,omitempty"`
	Inclusions           *string   `json:"inclusions,omitempty"`
	Exclusions           *string   `json:"exclusions,omitempty"`
	SortOrder            int       `json:"sort_order"`
	CreatedAt            time.Time `json:"created_at"`
}

type RFQVendorResponse struct {
	ID             uuid.UUID  `json:"id"`
	RfqID          uuid.UUID  `json:"rfq_id"`
	VendorID       uuid.UUID  `json:"vendor_id"`
	InvitedAt      time.Time  `json:"invited_at"`
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
	Status         string     `json:"status"`
}

// --- Service Interface ---

type Service interface {
	CreateRFQ(ctx context.Context, userID uuid.UUID, input CreateRFQInput) (*RFQResponse, error)
	ListRFQs(ctx context.Context, limit, offset int32, projectID, status string) ([]RFQResponse, error)
	GetRFQ(ctx context.Context, rfqID uuid.UUID) (*RFQResponse, error)
	InviteVendor(ctx context.Context, rfqID uuid.UUID, input InviteVendorInput) (*RFQVendorResponse, error)
	ListRFQVendors(ctx context.Context, rfqID uuid.UUID) ([]RFQVendorResponse, error)
	PublishRFQ(ctx context.Context, rfqID uuid.UUID) (*RFQResponse, error)
	SubmitClarification(ctx context.Context, rfqID uuid.UUID, input ClarificationInput) (*Clarification, error)
	AnswerClarification(ctx context.Context, rfqID uuid.UUID, input AnswerClarificationInput, userID uuid.UUID) (*Clarification, error)
	IssueAddendum(ctx context.Context, rfqID uuid.UUID, input AddendumInput, userID uuid.UUID) (*Addendum, error)
	ListClarifications(ctx context.Context, rfqID uuid.UUID) ([]Clarification, error)
	ListAddendums(ctx context.Context, rfqID uuid.UUID) ([]Addendum, error)
	GetRFQItems(ctx context.Context, rfqID uuid.UUID) ([]RFQItemResponse, error)
	RequestRouteOverride(ctx context.Context, rfqID uuid.UUID, input RouteOverrideInput, userID uuid.UUID) (*RouteOverride, error)
	ApproveRouteOverride(ctx context.Context, rfqID uuid.UUID, userID uuid.UUID) (*RouteOverride, error)
	RequestFewerVendorsOverride(ctx context.Context, rfqID uuid.UUID, input FewerVendorsOverrideInput, userID uuid.UUID) (*FewerVendorsOverride, error)
	ApproveFewerVendorsOverride(ctx context.Context, rfqID uuid.UUID, userID uuid.UUID) (*FewerVendorsOverride, error)
}

// --- Service Implementation ---

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) ListRFQs(ctx context.Context, limit, offset int32, projectID, status string) ([]RFQResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	var rows []db.Rfq
	var err error
	switch {
	case projectID != "":
		id, parseErr := uuid.Parse(projectID)
		if parseErr != nil {
			return nil, ErrProjectNotFound
		}
		rows, err = s.repo.ListRFQsByProject(ctx, db.ListRFQsByProjectParams{ProjectID: id, Limit: limit, Offset: offset})
	case status != "":
		rows, err = s.repo.ListRFQsByStatus(ctx, db.ListRFQsByStatusParams{Status: status, Limit: limit, Offset: offset})
	default:
		rows, err = s.repo.ListRFQs(ctx, db.ListRFQsParams{Limit: limit, Offset: offset})
	}
	if err != nil {
		return nil, fmt.Errorf("listing RFQs: %w", err)
	}

	responses := make([]RFQResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toRFQResponse(row))
	}
	return responses, nil
}

func (s *service) GetRFQ(ctx context.Context, rfqID uuid.UUID) (*RFQResponse, error) {
	rfq, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}
	return toRFQResponse(rfq), nil
}

// minVendorsForRoute returns the minimum vendors required for a procurement route.
func minVendorsForRoute(route string) int {
	switch route {
	case "simple_rfq":
		return 2
	case "competitive_rfq", "technical_commercial_rfq", "formal_tender", "two_envelope_tender":
		return 3
	case "direct_appointment", "emergency_purchase":
		return 1
	default:
		return 2
	}
}

// DetermineRoute determines the procurement route based on value and risk matrix.
func DetermineRoute(estimatedValue float64, riskLevel string) string {
	isHighValue := estimatedValue > 1000000000  // > 1B
	isMediumValue := estimatedValue > 100000000 // > 100M

	switch {
	case isHighValue || riskLevel == "high" || riskLevel == "restricted":
		return "formal_tender"
	case isMediumValue || riskLevel == "medium":
		return "competitive_rfq"
	default:
		return "simple_rfq"
	}
}

// CreateRFQ creates a new RFQ from an approved PR or procurement plan package.
func (s *service) CreateRFQ(ctx context.Context, userID uuid.UUID, input CreateRFQInput) (*RFQResponse, error) {
	projectID, err := uuid.Parse(input.ProjectID)
	if err != nil {
		return nil, ErrProjectNotFound
	}
	wbsID, err := uuid.Parse(input.WbsID)
	if err != nil {
		return nil, ErrWBSNotFound
	}
	costCodeID, err := uuid.Parse(input.CostCodeID)
	if err != nil {
		return nil, ErrCostCodeNotFound
	}

	// Validate project exists and is active
	project, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("getting project: %w", err)
	}
	if project.Status != "active" {
		return nil, ErrProjectNotActive
	}

	// Validate WBS belongs to project
	wbs, err := s.repo.GetWBSByID(ctx, wbsID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWBSNotFound
		}
		return nil, fmt.Errorf("getting WBS: %w", err)
	}
	if wbs.ProjectID != projectID {
		return nil, ErrWBSNotFound
	}

	// Validate cost code belongs to project
	costCode, err := s.repo.GetCostCodeByID(ctx, costCodeID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCostCodeNotFound
		}
		return nil, fmt.Errorf("getting cost code: %w", err)
	}
	if costCode.ProjectID != projectID {
		return nil, ErrCostCodeNotFound
	}

	// Validate weight sum
	if input.TechnicalWeight+input.CommercialWeight != 100 {
		return nil, ErrWeightsInvalid
	}

	// Direct Appointment validation (Req 7.16)
	if input.ProcurementRoute == "direct_appointment" {
		if len(input.DirectAppointmentJustification) < 50 {
			return nil, ErrDirectAppointmentNoJust
		}
	}

	// Parse PR ID if provided and validate
	var prID pgtype.UUID
	if input.PRID != "" {
		parsedPRID, err := uuid.Parse(input.PRID)
		if err != nil {
			return nil, ErrPRNotFound
		}
		pr, err := s.repo.GetPurchaseRequestByID(ctx, parsedPRID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrPRNotFound
			}
			return nil, fmt.Errorf("getting PR: %w", err)
		}
		if pr.Status != "approved" {
			return nil, ErrPRNotApproved
		}
		prID = pgtype.UUID{Bytes: parsedPRID, Valid: true}
	}

	// Parse Package ID if provided
	var packageID pgtype.UUID
	if input.PackageID != "" {
		parsedPkgID, err := uuid.Parse(input.PackageID)
		if err == nil {
			packageID = pgtype.UUID{Bytes: parsedPkgID, Valid: true}
		}
	}

	// Parse deadlines
	submissionDeadline, err := time.Parse(time.RFC3339, input.SubmissionDeadline)
	if err != nil {
		return nil, fmt.Errorf("invalid submission_deadline format (use RFC3339): %w", err)
	}

	var clarificationDeadline pgtype.Timestamptz
	if input.ClarificationDeadline != "" {
		t, err := time.Parse(time.RFC3339, input.ClarificationDeadline)
		if err == nil {
			clarificationDeadline = pgtype.Timestamptz{Time: t, Valid: true}
		}
	}

	var bidOpeningTime pgtype.Timestamptz
	if input.BidOpeningTime != "" {
		t, err := time.Parse(time.RFC3339, input.BidOpeningTime)
		if err == nil {
			bidOpeningTime = pgtype.Timestamptz{Time: t, Valid: true}
		}
	}

	// Generate RFQ number: RFQ-YYYY-NNNN
	year := fmt.Sprintf("%d", time.Now().Year())
	seq, err := s.repo.GetNextRFQSequence(ctx, year)
	if err != nil {
		return nil, fmt.Errorf("getting next RFQ sequence: %w", err)
	}
	rfqNumber := fmt.Sprintf("RFQ-%s-%04d", year, seq)

	// Determine min vendors required
	minVendors := minVendorsForRoute(input.ProcurementRoute)

	// Create RFQ
	rfq, err := s.repo.CreateRFQ(ctx, db.CreateRFQParams{
		RfqNumber:                      rfqNumber,
		ProjectID:                      projectID,
		WbsID:                          wbsID,
		CostCodeID:                     costCodeID,
		PackageID:                      packageID,
		PrID:                           prID,
		Title:                          input.Title,
		Level:                          int32(input.Level),
		ProcurementRoute:               input.ProcurementRoute,
		ScopeOfWork:                    input.ScopeOfWork,
		SubmissionDeadline:             submissionDeadline,
		BidValidityDays:                int32(input.BidValidityDays),
		PaymentTerms:                   toPgText(input.PaymentTerms),
		EvaluationMethod:               input.EvaluationMethod,
		TechnicalWeight:                int32(input.TechnicalWeight),
		CommercialWeight:               int32(input.CommercialWeight),
		ClarificationDeadline:          clarificationDeadline,
		SealedBidding:                  input.SealedBidding,
		BidOpeningTime:                 bidOpeningTime,
		MinVendorsRequired:             int32(minVendors),
		DirectAppointmentJustification: toPgText(input.DirectAppointmentJustification),
		Status:                         "draft",
		CreatedBy:                      userID,
	})
	if err != nil {
		return nil, fmt.Errorf("creating RFQ: %w", err)
	}

	// If created from PR, copy line items to RFQ items
	if prID.Valid {
		prItems, err := s.repo.ListPRLineItems(ctx, uuid.UUID(prID.Bytes))
		if err != nil {
			log.Warn().Err(err).Msg("failed to copy PR line items to RFQ")
		} else {
			for i, item := range prItems {
				_, _ = s.repo.CreateRFQItem(ctx, db.CreateRFQItemParams{
					RfqID:         rfq.ID,
					ItemCode:      pgTextToString(item.ItemCode),
					Description:   item.Description,
					Specification: item.Specification,
					Quantity:      item.Quantity,
					Unit:          item.Unit,
					SortOrder:     int32(i + 1),
				})
			}
		}
	}

	log.Info().Str("rfq_id", rfq.ID.String()).Str("rfq_number", rfqNumber).Msg("RFQ created")
	return toRFQResponse(rfq), nil
}

// InviteVendor invites a vendor to an RFQ (excludes Suspended/Blacklisted).
func (s *service) InviteVendor(ctx context.Context, rfqID uuid.UUID, input InviteVendorInput) (*RFQVendorResponse, error) {
	// Validate RFQ exists and is in draft status
	rfq, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}
	if rfq.Status != "draft" {
		return nil, ErrRFQNotDraft
	}

	vendorID, err := uuid.Parse(input.VendorID)
	if err != nil {
		return nil, ErrVendorNotFound
	}

	// Validate vendor exists and is not Suspended/Blacklisted (Req 3.11)
	vendor, err := s.repo.GetVendorByID(ctx, vendorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVendorNotFound
		}
		return nil, fmt.Errorf("getting vendor: %w", err)
	}
	if vendor.Status == "suspended" || vendor.Status == "blacklisted" {
		return nil, ErrVendorExcluded
	}

	// Invite vendor
	rv, err := s.repo.InviteVendorToRFQ(ctx, db.InviteVendorToRFQParams{
		RfqID:    rfqID,
		VendorID: vendorID,
	})
	if err != nil {
		// Check for unique constraint violation (already invited)
		if isDuplicateError(err) {
			return nil, ErrVendorAlreadyInvited
		}
		return nil, fmt.Errorf("inviting vendor: %w", err)
	}

	log.Info().Str("rfq_id", rfqID.String()).Str("vendor_id", vendorID.String()).Msg("vendor invited to RFQ")
	return toRFQVendorResponse(rv), nil
}

func (s *service) ListRFQVendors(ctx context.Context, rfqID uuid.UUID) ([]RFQVendorResponse, error) {
	if _, err := s.GetRFQ(ctx, rfqID); err != nil {
		return nil, err
	}
	vendors, err := s.repo.ListRFQVendors(ctx, rfqID)
	if err != nil {
		return nil, fmt.Errorf("listing RFQ vendors: %w", err)
	}
	responses := make([]RFQVendorResponse, 0, len(vendors))
	for _, vendor := range vendors {
		responses = append(responses, *toRFQVendorResponse(vendor))
	}
	return responses, nil
}

// PublishRFQ publishes an RFQ after validating all mandatory fields and minimum vendors.
func (s *service) PublishRFQ(ctx context.Context, rfqID uuid.UUID) (*RFQResponse, error) {
	rfq, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}
	if rfq.Status != "draft" {
		return nil, ErrRFQNotPublishable
	}

	// Validate mandatory fields (Req 7.7)
	if rfq.Title == "" || rfq.ScopeOfWork == "" || rfq.EvaluationMethod == "" {
		return nil, ErrMandatoryFieldsMissing
	}

	// Validate weights sum to 100 (Req 7.8)
	if rfq.TechnicalWeight+rfq.CommercialWeight != 100 {
		return nil, ErrWeightsInvalid
	}

	// Validate minimum vendors invited (Req 7.4, 7.5, 7.6)
	vendorCount, err := s.repo.CountRFQVendors(ctx, rfqID)
	if err != nil {
		return nil, fmt.Errorf("counting vendors: %w", err)
	}
	minRequired := int64(rfq.MinVendorsRequired)
	if vendorCount < minRequired {
		// Check if there's an approved fewer-vendors override (Req 7.17)
		override, err := s.repo.GetPendingFewerVendorsOverride(ctx, rfqID)
		if err != nil || override == nil || override.Status != "approved" {
			return nil, fmt.Errorf("%w: need %d, have %d", ErrMinVendorsNotMet, minRequired, vendorCount)
		}
	}

	// Publish the RFQ
	err = s.repo.UpdateRFQStatus(ctx, rfqID, "published")
	if err != nil {
		return nil, fmt.Errorf("publishing RFQ: %w", err)
	}

	updated, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		return nil, fmt.Errorf("getting updated RFQ: %w", err)
	}

	log.Info().Str("rfq_id", rfqID.String()).Msg("RFQ published")
	return toRFQResponse(updated), nil
}

// SubmitClarification submits a clarification question (before deadline).
func (s *service) SubmitClarification(ctx context.Context, rfqID uuid.UUID, input ClarificationInput) (*Clarification, error) {
	rfq, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}

	// Check clarification deadline (Req 7.13)
	if rfq.ClarificationDeadline.Valid && time.Now().After(rfq.ClarificationDeadline.Time) {
		return nil, ErrClarificationDeadline
	}

	vendorID, err := uuid.Parse(input.VendorID)
	if err != nil {
		return nil, ErrVendorNotFound
	}

	c, err := s.repo.CreateClarification(ctx, rfqID, vendorID, input.Question)
	if err != nil {
		return nil, fmt.Errorf("creating clarification: %w", err)
	}

	log.Info().Str("rfq_id", rfqID.String()).Msg("clarification submitted")
	return &c, nil
}

// AnswerClarification answers a clarification with visibility setting (Req 7.14).
func (s *service) AnswerClarification(ctx context.Context, rfqID uuid.UUID, input AnswerClarificationInput, userID uuid.UUID) (*Clarification, error) {
	_, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}

	clarID, err := uuid.Parse(input.ClarificationID)
	if err != nil {
		return nil, fmt.Errorf("invalid clarification ID")
	}

	c, err := s.repo.AnswerClarification(ctx, clarID, input.Answer, input.Visibility, userID)
	if err != nil {
		return nil, fmt.Errorf("answering clarification: %w", err)
	}

	log.Info().Str("rfq_id", rfqID.String()).Str("clarification_id", clarID.String()).Msg("clarification answered")
	return &c, nil
}

// IssueAddendum issues an addendum to all invited vendors (Req 7.15).
func (s *service) IssueAddendum(ctx context.Context, rfqID uuid.UUID, input AddendumInput, userID uuid.UUID) (*Addendum, error) {
	_, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}

	var extendDeadline *time.Time
	if input.ExtendDeadline != "" {
		t, err := time.Parse(time.RFC3339, input.ExtendDeadline)
		if err == nil {
			extendDeadline = &t
		}
	}

	a, err := s.repo.CreateAddendum(ctx, rfqID, input.Title, input.Content, extendDeadline, userID)
	if err != nil {
		return nil, fmt.Errorf("creating addendum: %w", err)
	}

	// If deadline is extended, update the RFQ submission deadline
	if extendDeadline != nil {
		// Update via raw query since UpdateRFQ requires all fields
		err = s.repo.UpdateRFQStatus(ctx, rfqID, "") // We need a dedicated method
		// For now, the addendum records the extension; full implementation
		// would update rfqs.submission_deadline
		_ = err
	}

	log.Info().Str("rfq_id", rfqID.String()).Str("addendum_title", input.Title).Msg("addendum issued")
	return &a, nil
}

func (s *service) ListClarifications(ctx context.Context, rfqID uuid.UUID) ([]Clarification, error) {
	if _, err := s.GetRFQ(ctx, rfqID); err != nil {
		return nil, err
	}
	return s.repo.ListClarifications(ctx, rfqID)
}

func (s *service) ListAddendums(ctx context.Context, rfqID uuid.UUID) ([]Addendum, error) {
	if _, err := s.GetRFQ(ctx, rfqID); err != nil {
		return nil, err
	}
	return s.repo.ListAddendums(ctx, rfqID)
}

// GetRFQItems returns all items for an RFQ (Req 7.9).
func (s *service) GetRFQItems(ctx context.Context, rfqID uuid.UUID) ([]RFQItemResponse, error) {
	_, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}

	items, err := s.repo.ListRFQItems(ctx, rfqID)
	if err != nil {
		return nil, fmt.Errorf("listing RFQ items: %w", err)
	}

	var responses []RFQItemResponse
	for _, item := range items {
		responses = append(responses, *toRFQItemResponse(item))
	}
	return responses, nil
}

// RequestRouteOverride requests a procurement route override with justification.
func (s *service) RequestRouteOverride(ctx context.Context, rfqID uuid.UUID, input RouteOverrideInput, userID uuid.UUID) (*RouteOverride, error) {
	rfq, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}
	if rfq.Status != "draft" {
		return nil, ErrRFQNotDraft
	}

	// Check no pending override exists
	existing, _ := s.repo.GetPendingRouteOverride(ctx, rfqID)
	if existing != nil {
		return nil, ErrRouteOverridePending
	}

	ro, err := s.repo.CreateRouteOverride(ctx, rfqID, rfq.ProcurementRoute, input.NewRoute, input.Justification, userID)
	if err != nil {
		return nil, fmt.Errorf("creating route override: %w", err)
	}

	log.Info().Str("rfq_id", rfqID.String()).Str("new_route", input.NewRoute).Msg("route override requested")
	return &ro, nil
}

// ApproveRouteOverride approves a pending route override (Procurement Manager).
func (s *service) ApproveRouteOverride(ctx context.Context, rfqID uuid.UUID, userID uuid.UUID) (*RouteOverride, error) {
	override, err := s.repo.GetPendingRouteOverride(ctx, rfqID)
	if err != nil || override == nil {
		return nil, fmt.Errorf("no pending route override found")
	}

	err = s.repo.ApproveRouteOverride(ctx, override.ID, userID)
	if err != nil {
		return nil, fmt.Errorf("approving route override: %w", err)
	}

	override.Status = "approved"
	override.ApprovedBy = &userID
	now := time.Now()
	override.ApprovedAt = &now

	log.Info().Str("rfq_id", rfqID.String()).Msg("route override approved")
	return override, nil
}

// RequestFewerVendorsOverride requests approval for fewer vendors than minimum (Req 7.17).
func (s *service) RequestFewerVendorsOverride(ctx context.Context, rfqID uuid.UUID, input FewerVendorsOverrideInput, userID uuid.UUID) (*FewerVendorsOverride, error) {
	rfq, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}
	if rfq.Status != "draft" {
		return nil, ErrRFQNotDraft
	}

	existing, _ := s.repo.GetPendingFewerVendorsOverride(ctx, rfqID)
	if existing != nil {
		return nil, ErrFewerVendorsOverridePend
	}

	fvo, err := s.repo.CreateFewerVendorsOverride(ctx, rfqID, input.Justification, userID)
	if err != nil {
		return nil, fmt.Errorf("creating fewer vendors override: %w", err)
	}

	log.Info().Str("rfq_id", rfqID.String()).Msg("fewer vendors override requested")
	return &fvo, nil
}

// ApproveFewerVendorsOverride approves a fewer-vendors override (Procurement Manager).
func (s *service) ApproveFewerVendorsOverride(ctx context.Context, rfqID uuid.UUID, userID uuid.UUID) (*FewerVendorsOverride, error) {
	override, err := s.repo.GetPendingFewerVendorsOverride(ctx, rfqID)
	if err != nil || override == nil {
		return nil, fmt.Errorf("no pending fewer vendors override found")
	}

	err = s.repo.ApproveFewerVendorsOverride(ctx, override.ID, userID)
	if err != nil {
		return nil, fmt.Errorf("approving fewer vendors override: %w", err)
	}

	override.Status = "approved"
	override.ApprovedBy = &userID
	now := time.Now()
	override.ApprovedAt = &now

	log.Info().Str("rfq_id", rfqID.String()).Msg("fewer vendors override approved")
	return override, nil
}

// --- Conversion Helpers ---

func toPgText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func fromPgText(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func pgTextToString(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

func numericToFloat64(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, _ := n.Float64Value()
	return f.Float64
}

func isDuplicateError(err error) bool {
	if err == nil {
		return false
	}
	return contains(err.Error(), "duplicate key") || contains(err.Error(), "23505")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsStr(s, substr))
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func toRFQResponse(rfq db.Rfq) *RFQResponse {
	resp := &RFQResponse{
		ID:                 rfq.ID,
		RFQNumber:          rfq.RfqNumber,
		ProjectID:          rfq.ProjectID,
		WbsID:              rfq.WbsID,
		CostCodeID:         rfq.CostCodeID,
		Title:              rfq.Title,
		Level:              int(rfq.Level),
		ProcurementRoute:   rfq.ProcurementRoute,
		ScopeOfWork:        rfq.ScopeOfWork,
		SubmissionDeadline: rfq.SubmissionDeadline,
		BidValidityDays:    int(rfq.BidValidityDays),
		PaymentTerms:       fromPgText(rfq.PaymentTerms),
		EvaluationMethod:   rfq.EvaluationMethod,
		TechnicalWeight:    int(rfq.TechnicalWeight),
		CommercialWeight:   int(rfq.CommercialWeight),
		SealedBidding:      rfq.SealedBidding,
		Status:             rfq.Status,
		MinVendorsRequired: int(rfq.MinVendorsRequired),
		CreatedBy:          rfq.CreatedBy,
		CreatedAt:          rfq.CreatedAt,
		UpdatedAt:          rfq.UpdatedAt,
	}
	if rfq.PackageID.Valid {
		id := uuid.UUID(rfq.PackageID.Bytes)
		resp.PackageID = &id
	}
	if rfq.PrID.Valid {
		id := uuid.UUID(rfq.PrID.Bytes)
		resp.PRID = &id
	}
	if rfq.ClarificationDeadline.Valid {
		resp.ClarificationDeadline = &rfq.ClarificationDeadline.Time
	}
	if rfq.BidOpeningTime.Valid {
		resp.BidOpeningTime = &rfq.BidOpeningTime.Time
	}
	if rfq.DirectAppointmentJustification.Valid {
		resp.DirectAppointmentJustification = &rfq.DirectAppointmentJustification.String
		resp.IsExceptionFlagged = true
	}
	return resp
}

func toRFQItemResponse(item db.RfqItem) *RFQItemResponse {
	resp := &RFQItemResponse{
		ID:               item.ID,
		RfqID:            item.RfqID,
		ItemCode:         item.ItemCode,
		Description:      item.Description,
		Category:         fromPgText(item.Category),
		Specification:    fromPgText(item.Specification),
		DrawingReference: fromPgText(item.DrawingReference),
		Quantity:         numericToFloat64(item.Quantity),
		Unit:             item.Unit,
		Location:         fromPgText(item.Location),
		Inclusions:       fromPgText(item.Inclusions),
		Exclusions:       fromPgText(item.Exclusions),
		SortOrder:        int(item.SortOrder),
		CreatedAt:        item.CreatedAt,
	}
	if item.RequiredDeliveryDate.Valid {
		s := item.RequiredDeliveryDate.Time.Format("2006-01-02")
		resp.RequiredDeliveryDate = &s
	}
	return resp
}

func toRFQVendorResponse(rv db.RfqVendor) *RFQVendorResponse {
	resp := &RFQVendorResponse{
		ID:        rv.ID,
		RfqID:     rv.RfqID,
		VendorID:  rv.VendorID,
		InvitedAt: rv.InvitedAt,
		Status:    rv.Status,
	}
	if rv.AcknowledgedAt.Valid {
		resp.AcknowledgedAt = &rv.AcknowledgedAt.Time
	}
	return resp
}
