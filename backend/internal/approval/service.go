package approval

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
	ErrMatrixNotFound       = errors.New("approval matrix not found")
	ErrRequestNotFound      = errors.New("approval request not found")
	ErrStepNotFound         = errors.New("approval step not found")
	ErrNotAuthorized        = errors.New("not authorized to perform this action")
	ErrAlreadyDecided       = errors.New("step already decided")
	ErrRejectReasonRequired = errors.New("rejection reason required (min 10 chars)")
	ErrSODViolation         = errors.New("segregation of duties violation")
	ErrNoMatchingMatrix     = errors.New("no matching approval matrix found")
	ErrInvalidObjectType    = errors.New("invalid object type")
	ErrRequestNotPending    = errors.New("request is not in a pending state")
	ErrInvalidStepCount     = errors.New("steps must be between 1 and 10")
	ErrInvalidSLAHours      = errors.New("SLA hours must be between 1 and 168")
	ErrInvalidDelegateDate  = errors.New("invalid delegate date range")
)

// Valid object types for approval
var validObjectTypes = map[string]bool{
	"project":          true,
	"purchase_request": true,
	"rfq":              true,
	"award":            true,
	"purchase_order":   true,
	"contract":         true,
	"variation_order":  true,
	"invoice":          true,
	"budget_revision":  true,
}

// --- Input Types ---

type SubmitApprovalInput struct {
	ObjectType       string  `json:"object_type" validate:"required"`
	ObjectID         string  `json:"object_id" validate:"required,uuid"`
	Value            float64 `json:"value" validate:"gte=0"`
	RiskLevel        string  `json:"risk_level,omitempty"`
	ProcurementRoute string  `json:"procurement_route,omitempty"`
}

type ApproveInput struct {
	Remarks    string `json:"remarks,omitempty"`
	DelegateOf string `json:"delegate_of,omitempty" validate:"omitempty,uuid"`
}

type RejectInput struct {
	Reason string `json:"reason" validate:"required,min=10"`
}

type ReviseInput struct {
	Comments string `json:"comments,omitempty"`
}

type ConfigureMatrixInput struct {
	ObjectType       string            `json:"object_type" validate:"required"`
	MinValue         *float64          `json:"min_value"`
	MaxValue         *float64          `json:"max_value"`
	RiskLevel        string            `json:"risk_level,omitempty"`
	ProcurementRoute string            `json:"procurement_route,omitempty"`
	ProjectID        string            `json:"project_id,omitempty" validate:"omitempty,uuid"`
	IsActive         bool              `json:"is_active"`
	Steps            []MatrixStepInput `json:"steps" validate:"required,min=1,max=10,dive"`
}

type MatrixStepInput struct {
	StepOrder      int    `json:"step_order" validate:"required,min=1,max=10"`
	ApproverRoleID string `json:"approver_role_id" validate:"required,uuid"`
	SLAHours       int    `json:"sla_hours" validate:"min=1,max=168"`
}

type CreateDelegateInput struct {
	DelegateUserID string `json:"delegate_user_id" validate:"required,uuid"`
	RoleID         string `json:"role_id" validate:"required,uuid"`
	StartDate      string `json:"start_date" validate:"required"`
	EndDate        string `json:"end_date,omitempty"`
}

// --- Response Types ---

type ApprovalMatrixResponse struct {
	ID               uuid.UUID                    `json:"id"`
	ObjectType       string                       `json:"object_type"`
	MinValue         *float64                     `json:"min_value,omitempty"`
	MaxValue         *float64                     `json:"max_value,omitempty"`
	RiskLevel        *string                      `json:"risk_level,omitempty"`
	ProcurementRoute *string                      `json:"procurement_route,omitempty"`
	ProjectID        *uuid.UUID                   `json:"project_id,omitempty"`
	IsActive         bool                         `json:"is_active"`
	Steps            []ApprovalMatrixStepResponse `json:"steps"`
	CreatedAt        time.Time                    `json:"created_at"`
}

type ApprovalMatrixStepResponse struct {
	ID             uuid.UUID `json:"id"`
	StepOrder      int       `json:"step_order"`
	ApproverRoleID uuid.UUID `json:"approver_role_id"`
	SLAHours       int       `json:"sla_hours"`
}

type ApprovalRequestResponse struct {
	ID          uuid.UUID              `json:"id"`
	ObjectType  string                 `json:"object_type"`
	ObjectID    uuid.UUID              `json:"object_id"`
	MatrixID    uuid.UUID              `json:"matrix_id"`
	Status      string                 `json:"status"`
	SubmittedBy uuid.UUID              `json:"submitted_by"`
	SubmittedAt time.Time              `json:"submitted_at"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	Steps       []ApprovalStepResponse `json:"steps,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
}

type ApprovalStepResponse struct {
	ID             uuid.UUID  `json:"id"`
	StepOrder      int        `json:"step_order"`
	ApproverRoleID uuid.UUID  `json:"approver_role_id"`
	ApproverID     *uuid.UUID `json:"approver_id,omitempty"`
	DelegateID     *uuid.UUID `json:"delegate_id,omitempty"`
	Decision       *string    `json:"decision,omitempty"`
	Remarks        *string    `json:"remarks,omitempty"`
	SLADeadline    time.Time  `json:"sla_deadline"`
	DecidedAt      *time.Time `json:"decided_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

type DelegateResponse struct {
	ID               uuid.UUID `json:"id"`
	UserID           uuid.UUID `json:"user_id"`
	UserName         string    `json:"user_name"`
	DelegateUserID   uuid.UUID `json:"delegate_user_id"`
	DelegateUserName string    `json:"delegate_user_name"`
	RoleID           uuid.UUID `json:"role_id"`
	RoleName         string    `json:"role_name"`
	StartDate        string    `json:"start_date"`
	EndDate          *string   `json:"end_date,omitempty"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
}

// DomainApprovalHandler receives status changes for domain objects backed by the approval engine.
type DomainApprovalHandler interface {
	OnApprovalStatusChanged(ctx context.Context, objectType string, objectID uuid.UUID, approvalStatus string) error
}

// --- Service Interface ---

type Service interface {
	GetApprovalMatrix(ctx context.Context) ([]ApprovalMatrixResponse, error)
	ConfigureApprovalMatrix(ctx context.Context, input ConfigureMatrixInput) (*ApprovalMatrixResponse, error)
	SubmitForApproval(ctx context.Context, userID uuid.UUID, input SubmitApprovalInput) (*ApprovalRequestResponse, error)
	GetLatestRequestByObject(ctx context.Context, objectType string, objectID uuid.UUID) (*ApprovalRequestResponse, error)
	Approve(ctx context.Context, requestID uuid.UUID, userID uuid.UUID, input ApproveInput) (*ApprovalRequestResponse, error)
	Reject(ctx context.Context, requestID uuid.UUID, userID uuid.UUID, input RejectInput) (*ApprovalRequestResponse, error)
	Revise(ctx context.Context, requestID uuid.UUID, userID uuid.UUID, input ReviseInput) (*ApprovalRequestResponse, error)
	GetPendingApprovals(ctx context.Context, userID uuid.UUID) ([]ApprovalRequestResponse, error)
	ListDelegates(ctx context.Context, userID uuid.UUID) ([]DelegateResponse, error)
	CreateDelegate(ctx context.Context, userID uuid.UUID, input CreateDelegateInput) (*DelegateResponse, error)
	RemoveDelegate(ctx context.Context, userID uuid.UUID, delegateID uuid.UUID) error
	SetDomainApprovalHandler(handler DomainApprovalHandler)
}

// --- Service Implementation ---

type service struct {
	repo          Repository
	domainHandler DomainApprovalHandler
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) SetDomainApprovalHandler(handler DomainApprovalHandler) {
	s.domainHandler = handler
}

// GetApprovalMatrix returns all active approval matrix configurations.
func (s *service) GetApprovalMatrix(ctx context.Context) ([]ApprovalMatrixResponse, error) {
	matrices, err := s.repo.ListApprovalMatrices(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing approval matrices: %w", err)
	}

	var responses []ApprovalMatrixResponse
	for _, m := range matrices {
		steps, err := s.repo.ListApprovalMatrixSteps(ctx, m.ID)
		if err != nil {
			return nil, fmt.Errorf("listing matrix steps: %w", err)
		}
		responses = append(responses, toMatrixResponse(m, steps))
	}
	return responses, nil
}

// ConfigureApprovalMatrix creates or updates an approval matrix with steps.
func (s *service) ConfigureApprovalMatrix(ctx context.Context, input ConfigureMatrixInput) (*ApprovalMatrixResponse, error) {
	if !validObjectTypes[input.ObjectType] {
		return nil, ErrInvalidObjectType
	}
	if len(input.Steps) < 1 || len(input.Steps) > 10 {
		return nil, ErrInvalidStepCount
	}
	for _, step := range input.Steps {
		if step.SLAHours < 1 || step.SLAHours > 168 {
			return nil, ErrInvalidSLAHours
		}
	}

	var minValue, maxValue pgtype.Numeric
	if input.MinValue != nil {
		_ = minValue.Scan(fmt.Sprintf("%.2f", *input.MinValue))
	}
	if input.MaxValue != nil {
		_ = maxValue.Scan(fmt.Sprintf("%.2f", *input.MaxValue))
	}

	var riskLevel, procRoute pgtype.Text
	if input.RiskLevel != "" {
		riskLevel = pgtype.Text{String: input.RiskLevel, Valid: true}
	}
	if input.ProcurementRoute != "" {
		procRoute = pgtype.Text{String: input.ProcurementRoute, Valid: true}
	}

	var projectID pgtype.UUID
	if input.ProjectID != "" {
		parsed, err := uuid.Parse(input.ProjectID)
		if err == nil {
			projectID = pgtype.UUID{Bytes: parsed, Valid: true}
		}
	}

	matrix, err := s.repo.CreateApprovalMatrix(ctx, db.CreateApprovalMatrixParams{
		ObjectType:       input.ObjectType,
		MinValue:         minValue,
		MaxValue:         maxValue,
		RiskLevel:        riskLevel,
		ProcurementRoute: procRoute,
		ProjectID:        projectID,
		IsActive:         input.IsActive,
	})
	if err != nil {
		return nil, fmt.Errorf("creating approval matrix: %w", err)
	}

	// Create steps
	var steps []db.ApprovalMatrixStep
	for _, stepInput := range input.Steps {
		roleID, err := uuid.Parse(stepInput.ApproverRoleID)
		if err != nil {
			return nil, fmt.Errorf("invalid approver_role_id: %w", err)
		}
		slaHours := int32(stepInput.SLAHours)
		if slaHours == 0 {
			slaHours = 48 // default
		}
		step, err := s.repo.CreateApprovalMatrixStep(ctx, db.CreateApprovalMatrixStepParams{
			MatrixID:       matrix.ID,
			StepOrder:      int32(stepInput.StepOrder),
			ApproverRoleID: roleID,
			SlaHours:       slaHours,
		})
		if err != nil {
			return nil, fmt.Errorf("creating matrix step: %w", err)
		}
		steps = append(steps, step)
	}

	log.Info().Str("matrix_id", matrix.ID.String()).Str("object_type", input.ObjectType).Msg("approval matrix configured")
	resp := toMatrixResponse(matrix, steps)
	return &resp, nil
}

// SubmitForApproval submits an object for approval with matrix matching.
func (s *service) SubmitForApproval(ctx context.Context, userID uuid.UUID, input SubmitApprovalInput) (*ApprovalRequestResponse, error) {
	if !validObjectTypes[input.ObjectType] {
		return nil, ErrInvalidObjectType
	}

	objectID, err := uuid.Parse(input.ObjectID)
	if err != nil {
		return nil, fmt.Errorf("invalid object_id: %w", err)
	}

	// Find matching matrix based on object type, value, risk, route
	var value pgtype.Numeric
	_ = value.Scan(fmt.Sprintf("%.2f", input.Value))

	var riskLevel, procRoute pgtype.Text
	if input.RiskLevel != "" {
		riskLevel = pgtype.Text{String: input.RiskLevel, Valid: true}
	}
	if input.ProcurementRoute != "" {
		procRoute = pgtype.Text{String: input.ProcurementRoute, Valid: true}
	}

	// Special routing: Direct Appointment requires PM→Legal→Director
	if input.ProcurementRoute == "direct_appointment" {
		matrix, err := s.repo.FindDirectAppointmentMatrix(ctx, input.ObjectType)
		if err == nil {
			return s.createApprovalRequest(ctx, userID, objectID, input.ObjectType, matrix)
		}
		// Fall through to normal matching if no special matrix
	}

	matrix, err := s.repo.FindApprovalMatrix(ctx, db.FindApprovalMatrixParams{
		ObjectType:       input.ObjectType,
		MinValue:         value,
		RiskLevel:        riskLevel,
		ProcurementRoute: procRoute,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNoMatchingMatrix
		}
		return nil, fmt.Errorf("finding approval matrix: %w", err)
	}

	return s.createApprovalRequest(ctx, userID, objectID, input.ObjectType, matrix)
}

func (s *service) GetLatestRequestByObject(ctx context.Context, objectType string, objectID uuid.UUID) (*ApprovalRequestResponse, error) {
	if !validObjectTypes[objectType] {
		return nil, ErrInvalidObjectType
	}

	request, err := s.repo.GetApprovalRequestByObject(ctx, objectType, objectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRequestNotFound
		}
		return nil, fmt.Errorf("getting approval request by object: %w", err)
	}

	steps, err := s.repo.ListApprovalSteps(ctx, request.ID)
	if err != nil {
		return nil, fmt.Errorf("listing approval steps: %w", err)
	}

	resp := toRequestResponse(request, steps)
	return &resp, nil
}

// createApprovalRequest creates the request and initializes the first step.
func (s *service) createApprovalRequest(ctx context.Context, userID uuid.UUID, objectID uuid.UUID, objectType string, matrix db.ApprovalMatrix) (*ApprovalRequestResponse, error) {
	// Create the approval request
	request, err := s.repo.CreateApprovalRequest(ctx, db.CreateApprovalRequestParams{
		ObjectType:  objectType,
		ObjectID:    objectID,
		MatrixID:    matrix.ID,
		Status:      "submitted",
		SubmittedBy: userID,
	})
	if err != nil {
		return nil, fmt.Errorf("creating approval request: %w", err)
	}

	// Get matrix steps
	matrixSteps, err := s.repo.ListApprovalMatrixSteps(ctx, matrix.ID)
	if err != nil {
		return nil, fmt.Errorf("listing matrix steps: %w", err)
	}

	// Create the first approval step
	if len(matrixSteps) > 0 {
		firstStep := matrixSteps[0]
		slaDeadline := time.Now().Add(time.Duration(firstStep.SlaHours) * time.Hour)
		_, err = s.repo.CreateApprovalStep(ctx, db.CreateApprovalStepParams{
			RequestID:      request.ID,
			StepOrder:      firstStep.StepOrder,
			ApproverRoleID: firstStep.ApproverRoleID,
			ApproverID:     pgtype.UUID{},
			SlaDeadline:    slaDeadline,
		})
		if err != nil {
			return nil, fmt.Errorf("creating first approval step: %w", err)
		}
	}

	log.Info().
		Str("request_id", request.ID.String()).
		Str("object_type", objectType).
		Str("object_id", objectID.String()).
		Msg("approval request submitted")

	if err := s.notifyDomainStatus(ctx, objectType, objectID, "submitted"); err != nil {
		return nil, err
	}

	return s.getRequestResponse(ctx, request.ID)
}

// Approve approves the current step and advances to the next step or completes.
func (s *service) Approve(ctx context.Context, requestID uuid.UUID, userID uuid.UUID, input ApproveInput) (*ApprovalRequestResponse, error) {
	request, err := s.repo.GetApprovalRequestByID(ctx, requestID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRequestNotFound
		}
		return nil, fmt.Errorf("getting request: %w", err)
	}

	if request.Status != "submitted" && request.Status != "in_review" {
		return nil, ErrRequestNotPending
	}

	// Get current pending step
	currentStep, err := s.repo.GetCurrentApprovalStep(ctx, requestID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrStepNotFound
		}
		return nil, fmt.Errorf("getting current step: %w", err)
	}

	// Check SOD: approver cannot be the submitter
	if userID == request.SubmittedBy {
		return nil, ErrSODViolation
	}

	// Check user has the required role (or is a delegate)
	hasRole, err := s.repo.UserHasRole(ctx, userID, currentStep.ApproverRoleID)
	if err != nil {
		return nil, fmt.Errorf("checking user role: %w", err)
	}

	var delegateID pgtype.UUID
	if !hasRole {
		// Check if user is a configured delegate
		isDelegate, err := s.repo.IsUserDelegate(ctx, userID, currentStep.ApproverRoleID)
		if err != nil || !isDelegate {
			return nil, ErrNotAuthorized
		}
		delegateID = pgtype.UUID{Bytes: userID, Valid: true}
	}

	// Record the decision
	var remarks pgtype.Text
	if input.Remarks != "" {
		remarks = pgtype.Text{String: input.Remarks, Valid: true}
	}

	err = s.repo.DecideApprovalStep(ctx, db.DecideApprovalStepParams{
		ID:         currentStep.ID,
		Decision:   pgtype.Text{String: "approved", Valid: true},
		Remarks:    remarks,
		ApproverID: pgtype.UUID{Bytes: userID, Valid: true},
		DelegateID: delegateID,
	})
	if err != nil {
		return nil, fmt.Errorf("deciding step: %w", err)
	}

	// Check if there are more steps
	matrixSteps, err := s.repo.ListApprovalMatrixSteps(ctx, request.MatrixID)
	if err != nil {
		return nil, fmt.Errorf("listing matrix steps: %w", err)
	}

	nextStepOrder := currentStep.StepOrder + 1
	var nextMatrixStep *db.ApprovalMatrixStep
	for i := range matrixSteps {
		if matrixSteps[i].StepOrder == nextStepOrder {
			nextMatrixStep = &matrixSteps[i]
			break
		}
	}

	if nextMatrixStep != nil {
		// Create next step
		slaDeadline := time.Now().Add(time.Duration(nextMatrixStep.SlaHours) * time.Hour)
		_, err = s.repo.CreateApprovalStep(ctx, db.CreateApprovalStepParams{
			RequestID:      requestID,
			StepOrder:      nextMatrixStep.StepOrder,
			ApproverRoleID: nextMatrixStep.ApproverRoleID,
			ApproverID:     pgtype.UUID{},
			SlaDeadline:    slaDeadline,
		})
		if err != nil {
			return nil, fmt.Errorf("creating next step: %w", err)
		}
		// Update status to in_review
		if err := s.repo.UpdateApprovalRequestStatus(ctx, db.UpdateApprovalRequestStatusParams{
			ID: requestID, Status: "in_review",
		}); err != nil {
			return nil, fmt.Errorf("updating request status: %w", err)
		}
		if err := s.notifyDomainStatus(ctx, request.ObjectType, request.ObjectID, "in_review"); err != nil {
			return nil, err
		}
	} else {
		// All steps completed - mark as approved
		if err := s.repo.CompleteApprovalRequest(ctx, db.CompleteApprovalRequestParams{
			ID: requestID, Status: "approved",
		}); err != nil {
			return nil, fmt.Errorf("completing request: %w", err)
		}
		if err := s.notifyDomainStatus(ctx, request.ObjectType, request.ObjectID, "approved"); err != nil {
			return nil, err
		}
	}

	log.Info().Str("request_id", requestID.String()).Int32("step", currentStep.StepOrder).Msg("approval step approved")
	return s.getRequestResponse(ctx, requestID)
}

// Reject rejects the current step with a mandatory reason (min 10 chars).
func (s *service) Reject(ctx context.Context, requestID uuid.UUID, userID uuid.UUID, input RejectInput) (*ApprovalRequestResponse, error) {
	if len(input.Reason) < 10 {
		return nil, ErrRejectReasonRequired
	}

	request, err := s.repo.GetApprovalRequestByID(ctx, requestID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRequestNotFound
		}
		return nil, fmt.Errorf("getting request: %w", err)
	}

	if request.Status != "submitted" && request.Status != "in_review" {
		return nil, ErrRequestNotPending
	}

	currentStep, err := s.repo.GetCurrentApprovalStep(ctx, requestID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrStepNotFound
		}
		return nil, fmt.Errorf("getting current step: %w", err)
	}

	// Check authorization
	hasRole, err := s.repo.UserHasRole(ctx, userID, currentStep.ApproverRoleID)
	if err != nil {
		return nil, fmt.Errorf("checking user role: %w", err)
	}
	var delegateID pgtype.UUID
	if !hasRole {
		isDelegate, err := s.repo.IsUserDelegate(ctx, userID, currentStep.ApproverRoleID)
		if err != nil || !isDelegate {
			return nil, ErrNotAuthorized
		}
		delegateID = pgtype.UUID{Bytes: userID, Valid: true}
	}

	// Record rejection
	err = s.repo.DecideApprovalStep(ctx, db.DecideApprovalStepParams{
		ID:         currentStep.ID,
		Decision:   pgtype.Text{String: "rejected", Valid: true},
		Remarks:    pgtype.Text{String: input.Reason, Valid: true},
		ApproverID: pgtype.UUID{Bytes: userID, Valid: true},
		DelegateID: delegateID,
	})
	if err != nil {
		return nil, fmt.Errorf("deciding step: %w", err)
	}

	// Mark request as rejected
	if err := s.repo.CompleteApprovalRequest(ctx, db.CompleteApprovalRequestParams{
		ID: requestID, Status: "rejected",
	}); err != nil {
		return nil, fmt.Errorf("rejecting request: %w", err)
	}
	if err := s.notifyDomainStatus(ctx, request.ObjectType, request.ObjectID, "rejected"); err != nil {
		return nil, err
	}

	log.Info().Str("request_id", requestID.String()).Msg("approval request rejected")
	return s.getRequestResponse(ctx, requestID)
}

// Revise requests revision, restarting the workflow from step 1.
func (s *service) Revise(ctx context.Context, requestID uuid.UUID, userID uuid.UUID, input ReviseInput) (*ApprovalRequestResponse, error) {
	request, err := s.repo.GetApprovalRequestByID(ctx, requestID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRequestNotFound
		}
		return nil, fmt.Errorf("getting request: %w", err)
	}

	if request.Status != "submitted" && request.Status != "in_review" {
		return nil, ErrRequestNotPending
	}

	currentStep, err := s.repo.GetCurrentApprovalStep(ctx, requestID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrStepNotFound
		}
		return nil, fmt.Errorf("getting current step: %w", err)
	}

	// Check authorization
	hasRole, err := s.repo.UserHasRole(ctx, userID, currentStep.ApproverRoleID)
	if err != nil {
		return nil, fmt.Errorf("checking user role: %w", err)
	}
	if !hasRole {
		isDelegate, err := s.repo.IsUserDelegate(ctx, userID, currentStep.ApproverRoleID)
		if err != nil || !isDelegate {
			return nil, ErrNotAuthorized
		}
	}

	// Record revision request on current step
	var remarks pgtype.Text
	if input.Comments != "" {
		remarks = pgtype.Text{String: input.Comments, Valid: true}
	}
	err = s.repo.DecideApprovalStep(ctx, db.DecideApprovalStepParams{
		ID:         currentStep.ID,
		Decision:   pgtype.Text{String: "revision_requested", Valid: true},
		Remarks:    remarks,
		ApproverID: pgtype.UUID{Bytes: userID, Valid: true},
		DelegateID: pgtype.UUID{},
	})
	if err != nil {
		return nil, fmt.Errorf("deciding step: %w", err)
	}

	// Set status to need_revision (submitter can resubmit, restarts from step 1)
	if err := s.repo.UpdateApprovalRequestStatus(ctx, db.UpdateApprovalRequestStatusParams{
		ID: requestID, Status: "need_revision",
	}); err != nil {
		return nil, fmt.Errorf("updating request status: %w", err)
	}
	if err := s.notifyDomainStatus(ctx, request.ObjectType, request.ObjectID, "need_revision"); err != nil {
		return nil, err
	}

	log.Info().Str("request_id", requestID.String()).Msg("revision requested")
	return s.getRequestResponse(ctx, requestID)
}

// GetPendingApprovals returns pending approvals for the current user based on roles.
func (s *service) GetPendingApprovals(ctx context.Context, userID uuid.UUID) ([]ApprovalRequestResponse, error) {
	// Get user's role IDs
	roleIDs, err := s.repo.GetUserRoleIDs(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("getting user roles: %w", err)
	}

	if len(roleIDs) == 0 {
		return []ApprovalRequestResponse{}, nil
	}

	// Find pending steps for any of the user's roles
	var allSteps []db.ApprovalStep
	for _, roleID := range roleIDs {
		steps, err := s.repo.ListPendingApprovalStepsByRole(ctx, roleID)
		if err != nil {
			return nil, fmt.Errorf("listing pending steps: %w", err)
		}
		allSteps = append(allSteps, steps...)
	}

	// Deduplicate by request ID and build responses
	seen := make(map[uuid.UUID]bool)
	var responses []ApprovalRequestResponse
	for _, step := range allSteps {
		if seen[step.RequestID] {
			continue
		}
		seen[step.RequestID] = true

		resp, err := s.getRequestResponse(ctx, step.RequestID)
		if err != nil {
			continue
		}
		responses = append(responses, *resp)
	}

	return responses, nil
}

func (s *service) ListDelegates(ctx context.Context, userID uuid.UUID) ([]DelegateResponse, error) {
	records, err := s.repo.ListApprovalDelegates(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("listing delegates: %w", err)
	}
	responses := make([]DelegateResponse, 0, len(records))
	for _, record := range records {
		responses = append(responses, toDelegateResponse(record))
	}
	return responses, nil
}

func (s *service) CreateDelegate(ctx context.Context, userID uuid.UUID, input CreateDelegateInput) (*DelegateResponse, error) {
	delegateUserID, err := uuid.Parse(input.DelegateUserID)
	if err != nil {
		return nil, fmt.Errorf("invalid delegate_user_id: %w", err)
	}
	roleID, err := uuid.Parse(input.RoleID)
	if err != nil {
		return nil, fmt.Errorf("invalid role_id: %w", err)
	}
	startDate, err := time.Parse("2006-01-02", input.StartDate)
	if err != nil {
		return nil, ErrInvalidDelegateDate
	}
	var endDate pgtype.Date
	if input.EndDate != "" {
		parsedEndDate, err := time.Parse("2006-01-02", input.EndDate)
		if err != nil {
			return nil, ErrInvalidDelegateDate
		}
		if parsedEndDate.Before(startDate) {
			return nil, ErrInvalidDelegateDate
		}
		endDate = pgtype.Date{Time: parsedEndDate, Valid: true}
	}

	record, err := s.repo.CreateApprovalDelegate(ctx, CreateApprovalDelegateParams{
		UserID:         userID,
		DelegateUserID: delegateUserID,
		RoleID:         roleID,
		StartDate:      startDate,
		EndDate:        endDate,
	})
	if err != nil {
		return nil, fmt.Errorf("creating delegate: %w", err)
	}
	response := toDelegateResponse(record)
	return &response, nil
}

func (s *service) RemoveDelegate(ctx context.Context, userID uuid.UUID, delegateID uuid.UUID) error {
	if err := s.repo.DeleteApprovalDelegate(ctx, userID, delegateID); err != nil {
		return fmt.Errorf("removing delegate: %w", err)
	}
	return nil
}

// --- Helper Methods ---

func (s *service) getRequestResponse(ctx context.Context, requestID uuid.UUID) (*ApprovalRequestResponse, error) {
	request, err := s.repo.GetApprovalRequestByID(ctx, requestID)
	if err != nil {
		return nil, err
	}

	steps, err := s.repo.ListApprovalSteps(ctx, requestID)
	if err != nil {
		return nil, err
	}

	resp := toRequestResponse(request, steps)
	return &resp, nil
}

func (s *service) notifyDomainStatus(ctx context.Context, objectType string, objectID uuid.UUID, approvalStatus string) error {
	if s.domainHandler == nil {
		return nil
	}
	if err := s.domainHandler.OnApprovalStatusChanged(ctx, objectType, objectID, approvalStatus); err != nil {
		return fmt.Errorf("updating approved domain object: %w", err)
	}
	return nil
}

func toMatrixResponse(m db.ApprovalMatrix, steps []db.ApprovalMatrixStep) ApprovalMatrixResponse {
	resp := ApprovalMatrixResponse{
		ID:         m.ID,
		ObjectType: m.ObjectType,
		IsActive:   m.IsActive,
		CreatedAt:  m.CreatedAt,
	}
	if m.MinValue.Valid {
		f, _ := m.MinValue.Float64Value()
		val := f.Float64
		resp.MinValue = &val
	}
	if m.MaxValue.Valid {
		f, _ := m.MaxValue.Float64Value()
		val := f.Float64
		resp.MaxValue = &val
	}
	if m.RiskLevel.Valid {
		resp.RiskLevel = &m.RiskLevel.String
	}
	if m.ProcurementRoute.Valid {
		resp.ProcurementRoute = &m.ProcurementRoute.String
	}
	if m.ProjectID.Valid {
		id := uuid.UUID(m.ProjectID.Bytes)
		resp.ProjectID = &id
	}
	for _, step := range steps {
		resp.Steps = append(resp.Steps, ApprovalMatrixStepResponse{
			ID:             step.ID,
			StepOrder:      int(step.StepOrder),
			ApproverRoleID: step.ApproverRoleID,
			SLAHours:       int(step.SlaHours),
		})
	}
	return resp
}

func toRequestResponse(r db.ApprovalRequest, steps []db.ApprovalStep) ApprovalRequestResponse {
	resp := ApprovalRequestResponse{
		ID:          r.ID,
		ObjectType:  r.ObjectType,
		ObjectID:    r.ObjectID,
		MatrixID:    r.MatrixID,
		Status:      r.Status,
		SubmittedBy: r.SubmittedBy,
		SubmittedAt: r.SubmittedAt,
		CreatedAt:   r.CreatedAt,
	}
	if r.CompletedAt.Valid {
		resp.CompletedAt = &r.CompletedAt.Time
	}
	for _, step := range steps {
		stepResp := ApprovalStepResponse{
			ID:             step.ID,
			StepOrder:      int(step.StepOrder),
			ApproverRoleID: step.ApproverRoleID,
			SLADeadline:    step.SlaDeadline,
			CreatedAt:      step.CreatedAt,
		}
		if step.ApproverID.Valid {
			id := uuid.UUID(step.ApproverID.Bytes)
			stepResp.ApproverID = &id
		}
		if step.DelegateID.Valid {
			id := uuid.UUID(step.DelegateID.Bytes)
			stepResp.DelegateID = &id
		}
		if step.Decision.Valid {
			stepResp.Decision = &step.Decision.String
		}
		if step.Remarks.Valid {
			stepResp.Remarks = &step.Remarks.String
		}
		if step.DecidedAt.Valid {
			stepResp.DecidedAt = &step.DecidedAt.Time
		}
		resp.Steps = append(resp.Steps, stepResp)
	}
	return resp
}

func toDelegateResponse(record ApprovalDelegateRecord) DelegateResponse {
	resp := DelegateResponse{
		ID:               record.ID,
		UserID:           record.UserID,
		UserName:         record.UserName,
		DelegateUserID:   record.DelegateUserID,
		DelegateUserName: record.DelegateUserName,
		RoleID:           record.RoleID,
		RoleName:         record.RoleName,
		StartDate:        record.StartDate.Format("2006-01-02"),
		IsActive:         record.IsActive,
		CreatedAt:        record.CreatedAt,
	}
	if record.EndDate.Valid {
		endDate := record.EndDate.Time.Format("2006-01-02")
		resp.EndDate = &endDate
	}
	return resp
}
