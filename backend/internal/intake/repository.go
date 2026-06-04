package intake

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) GetNextRequestSequence(ctx context.Context) (int64, error) {
	var seq int64
	err := r.db.QueryRow(ctx, `SELECT nextval('intake_request_number_seq')`).Scan(&seq)
	return seq, err
}

func (r *repository) CreateRequest(ctx context.Context, input createRecord) (*requestRecord, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO intake_requests (
			request_number,
			request_type,
			project_id,
			wbs_id,
			cost_code_id,
			budget_line_id,
			category,
			title,
			description,
			required_date,
			estimated_amount,
			urgency,
			answers,
			status,
			policy_status,
			policy_result,
			matched_package_id,
			duplicate_of,
			created_by,
			submitted_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, nullif($7, ''), $8, nullif($9, ''),
			$10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20
		)
		RETURNING
			id,
			request_number,
			request_type,
			project_id,
			wbs_id,
			cost_code_id,
			budget_line_id,
			category,
			title,
			description,
			required_date,
			estimated_amount,
			urgency,
			answers,
			status,
			policy_status,
			policy_result,
			matched_package_id,
			duplicate_of,
			created_by,
			submitted_at,
			converted_pr_id,
			created_at,
			updated_at
	`,
		input.RequestNumber,
		input.RequestType,
		input.ProjectID,
		input.WbsID,
		input.CostCodeID,
		input.BudgetLineID,
		input.Category,
		input.Title,
		input.Description,
		input.RequiredDate,
		input.EstimatedAmount,
		input.Urgency,
		input.AnswersJSON,
		input.Status,
		input.PolicyStatus,
		input.PolicyResult,
		input.MatchedPackageID,
		input.DuplicateOf,
		input.CreatedBy,
		input.SubmittedAt,
	)
	return scanRequest(row)
}

func (r *repository) GetRequestByID(ctx context.Context, id uuid.UUID) (*requestRecord, error) {
	row := r.db.QueryRow(ctx, `
		SELECT
			id,
			request_number,
			request_type,
			project_id,
			wbs_id,
			cost_code_id,
			budget_line_id,
			category,
			title,
			description,
			required_date,
			estimated_amount,
			urgency,
			answers,
			status,
			policy_status,
			policy_result,
			matched_package_id,
			duplicate_of,
			created_by,
			submitted_at,
			converted_pr_id,
			created_at,
			updated_at
		FROM intake_requests
		WHERE id = $1
	`, id)
	return scanRequest(row)
}

func (r *repository) ListRequests(ctx context.Context, userID uuid.UUID, input ListInput) ([]requestRecord, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			id,
			request_number,
			request_type,
			project_id,
			wbs_id,
			cost_code_id,
			budget_line_id,
			category,
			title,
			description,
			required_date,
			estimated_amount,
			urgency,
			answers,
			status,
			policy_status,
			policy_result,
			matched_package_id,
			duplicate_of,
			created_by,
			submitted_at,
			converted_pr_id,
			created_at,
			updated_at
		FROM intake_requests
		WHERE created_by = $1
			AND ($2 = '' OR status = $2)
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`, userID, input.Status, input.Limit, input.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	requests := make([]requestRecord, 0)
	for rows.Next() {
		record, err := scanRequest(rows)
		if err != nil {
			return nil, err
		}
		requests = append(requests, *record)
	}
	return requests, rows.Err()
}

func (r *repository) MarkConvertedToPR(ctx context.Context, id uuid.UUID, prID uuid.UUID) (*requestRecord, error) {
	row := r.db.QueryRow(ctx, `
		UPDATE intake_requests
		SET status = 'converted_to_pr',
			converted_pr_id = $2,
			updated_at = NOW()
		WHERE id = $1
			AND status = 'submitted'
			AND converted_pr_id IS NULL
		RETURNING
			id,
			request_number,
			request_type,
			project_id,
			wbs_id,
			cost_code_id,
			budget_line_id,
			category,
			title,
			description,
			required_date,
			estimated_amount,
			urgency,
			answers,
			status,
			policy_status,
			policy_result,
			matched_package_id,
			duplicate_of,
			created_by,
			submitted_at,
			converted_pr_id,
			created_at,
			updated_at
	`, id, prID)
	return scanRequest(row)
}

func (r *repository) ListRequestTypeDefinitions(ctx context.Context) ([]RequestTypeDefinition, error) {
	rows, err := r.db.Query(ctx, `
		SELECT request_type, label, description, route_hint, questions
		FROM intake_request_types
		WHERE is_active = true
		ORDER BY sort_order, label
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	definitions := make([]RequestTypeDefinition, 0)
	for rows.Next() {
		var definition RequestTypeDefinition
		var requestType string
		var questions []byte
		if err := rows.Scan(
			&requestType,
			&definition.Label,
			&definition.Description,
			&definition.RouteHint,
			&questions,
		); err != nil {
			return nil, err
		}
		definition.Type = RequestType(requestType)
		if err := json.Unmarshal(questions, &definition.Questions); err != nil {
			return nil, err
		}
		definitions = append(definitions, definition)
	}
	return definitions, rows.Err()
}

func (r *repository) CountRequestsByStatus(ctx context.Context, userID uuid.UUID) (map[string]int64, error) {
	rows, err := r.db.Query(ctx, `
		SELECT status, policy_status, COUNT(*)
		FROM intake_requests
		WHERE created_by = $1
		GROUP BY status, policy_status
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := map[string]int64{
		"total":           0,
		"draft":           0,
		"submitted":       0,
		"needs_revision":  0,
		"converted_to_pr": 0,
		"blocked":         0,
		"warning":         0,
	}

	for rows.Next() {
		var status string
		var policyStatus string
		var count int64
		if err := rows.Scan(&status, &policyStatus, &count); err != nil {
			return nil, err
		}
		counts["total"] += count
		counts[status] += count
		if policyStatus == string(PolicyStatusBlocked) {
			counts["blocked"] += count
		}
		if policyStatus == string(PolicyStatusWarning) {
			counts["warning"] += count
		}
	}
	return counts, rows.Err()
}

func (r *repository) FindBudget(ctx context.Context, projectID uuid.UUID, wbsID uuid.UUID, costCodeID uuid.UUID) (*BudgetSnapshot, error) {
	var budgetLineID uuid.UUID
	var approved pgtype.Numeric
	var committed pgtype.Numeric
	var actual pgtype.Numeric
	var available pgtype.Numeric

	err := r.db.QueryRow(ctx, `
		SELECT
			id,
			CASE WHEN revised_budget > 0 THEN revised_budget ELSE approved_budget END AS approved_budget,
			committed_cost,
			actual_cost,
			(CASE WHEN revised_budget > 0 THEN revised_budget ELSE approved_budget END) - committed_cost - actual_cost AS available_budget
		FROM budget_lines
		WHERE project_id = $1
			AND wbs_id = $2
			AND cost_code_id = $3
	`, projectID, wbsID, costCodeID).Scan(&budgetLineID, &approved, &committed, &actual, &available)
	if err != nil {
		return nil, err
	}

	approvedFloat := numericToFloat64(approved)
	committedFloat := numericToFloat64(committed)
	actualFloat := numericToFloat64(actual)
	availableFloat := numericToFloat64(available)

	return &BudgetSnapshot{
		BudgetLineID:    &budgetLineID,
		ApprovedBudget:  approvedFloat,
		CommittedCost:   committedFloat,
		ActualCost:      actualFloat,
		AvailableBudget: availableFloat,
	}, nil
}

func (r *repository) FindPackageMatch(ctx context.Context, projectID uuid.UUID, wbsID uuid.UUID, costCodeID uuid.UUID) (*PackageMatch, error) {
	var match PackageMatch
	var estimated pgtype.Numeric
	err := r.db.QueryRow(ctx, `
		SELECT
			pp.id,
			pp.package_code,
			pp.description,
			pp.procurement_route,
			pp.estimated_value
		FROM procurement_packages pp
		JOIN procurement_plans pl ON pl.id = pp.plan_id
		WHERE pl.project_id = $1
			AND pp.wbs_id = $2
			AND pp.cost_code_id = $3
			AND pl.status IN ('approved', 'locked')
			AND pp.status IN ('planned', 'in_progress')
		ORDER BY pp.created_at DESC
		LIMIT 1
	`, projectID, wbsID, costCodeID).Scan(
		&match.ID,
		&match.PackageCode,
		&match.Description,
		&match.ProcurementRoute,
		&estimated,
	)
	if err != nil {
		return nil, err
	}
	match.EstimatedValue = numericToFloat64(estimated)
	return &match, nil
}

func (r *repository) FindDuplicateRequests(ctx context.Context, userID uuid.UUID, input PolicyCheckInput) ([]DuplicateMatch, error) {
	title := strings.TrimSpace(input.Title)
	if len(title) < 4 {
		return []DuplicateMatch{}, nil
	}

	projectID := parseOptionalUUID(input.ProjectID)
	projectClause := ""
	args := []interface{}{userID, title}
	if projectID != nil {
		projectClause = "AND project_id = $3"
		args = append(args, *projectID)
	}

	query := fmt.Sprintf(`
		SELECT id, 'intake_request' AS source_type, request_number, title, status, created_at
		FROM intake_requests
		WHERE created_by = $1
			AND status <> 'cancelled'
			AND created_at >= NOW() - INTERVAL '120 days'
			AND (
				lower(title) = lower($2)
				OR title ILIKE '%%' || $2 || '%%'
				OR $2 ILIKE '%%' || title || '%%'
			)
			%s
		ORDER BY created_at DESC
		LIMIT 5
	`, projectClause)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	matches := make([]DuplicateMatch, 0)
	for rows.Next() {
		var match DuplicateMatch
		if err := rows.Scan(&match.ID, &match.SourceType, &match.ReferenceNumber, &match.Title, &match.Status, &match.CreatedAt); err != nil {
			return nil, err
		}
		match.SimilarityReason = "Similar intake title in the last 120 days"
		matches = append(matches, match)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	prMatches, err := r.findSimilarPurchaseRequests(ctx, projectID, title)
	if err != nil {
		return nil, err
	}
	matches = append(matches, prMatches...)
	return matches, nil
}

func (r *repository) FindRoutingRule(ctx context.Context, input PolicyCheckInput) (*RoutingRule, error) {
	var rule RoutingRule
	err := r.db.QueryRow(ctx, `
		SELECT preferred_route, COALESCE(required_approval_role, '')
		FROM intake_routing_rules
		WHERE request_type = $1
			AND is_active = true
			AND (category IS NULL OR category = '' OR lower(category) = lower($2))
			AND (min_amount IS NULL OR min_amount <= $3)
			AND (max_amount IS NULL OR max_amount >= $3)
		ORDER BY
			CASE WHEN category IS NULL OR category = '' THEN 1 ELSE 0 END,
			min_amount DESC NULLS LAST
		LIMIT 1
	`, input.RequestType, input.Category, input.EstimatedAmount).Scan(&rule.PreferredRoute, &rule.RequiredRole)
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *repository) FindCatalogRecommendations(ctx context.Context, input RecommendationInput) ([]CatalogRecommendation, error) {
	search := strings.TrimSpace(input.Query)
	category := strings.TrimSpace(input.Category)
	rows, err := r.db.Query(ctx, `
		WITH material_matches AS (
			SELECT
				cm.id,
				'material' AS item_type,
				cm.name,
				cm.category,
				cm.vendor_id,
				v.vendor_name,
				cm.unit,
				cm.indicative_price,
				cm.currency,
				CASE
					WHEN lower(cm.category) = lower($2) THEN 'category match'
					WHEN cm.name ILIKE '%' || $1 || '%' THEN 'name match'
					ELSE 'approved material'
				END AS match_reason,
				cm.created_at
			FROM catalog_materials cm
			JOIN vendors v ON v.id = cm.vendor_id
			WHERE cm.status = 'approved'
				AND v.status IN ('registered', 'qualified', 'preferred')
				AND (
					$1 = ''
					OR cm.name ILIKE '%' || $1 || '%'
					OR cm.specification ILIKE '%' || $1 || '%'
					OR cm.category ILIKE '%' || $1 || '%'
				)
				AND ($2 = '' OR cm.category ILIKE '%' || $2 || '%' OR COALESCE(cm.internal_category, '') ILIKE '%' || $2 || '%')
		),
		service_matches AS (
			SELECT
				cs.id,
				'service' AS item_type,
				cs.service_name AS name,
				cs.category,
				cs.vendor_id,
				v.vendor_name,
				NULL::varchar AS unit,
				NULL::numeric AS indicative_price,
				NULL::varchar AS currency,
				CASE
					WHEN lower(cs.category) = lower($2) THEN 'category match'
					WHEN cs.service_name ILIKE '%' || $1 || '%' THEN 'name match'
					ELSE 'approved service'
				END AS match_reason,
				cs.created_at
			FROM catalog_services cs
			JOIN vendors v ON v.id = cs.vendor_id
			WHERE cs.status = 'approved'
				AND v.status IN ('registered', 'qualified', 'preferred')
				AND (
					$1 = ''
					OR cs.service_name ILIKE '%' || $1 || '%'
					OR cs.scope_description ILIKE '%' || $1 || '%'
					OR cs.category ILIKE '%' || $1 || '%'
				)
				AND ($2 = '' OR cs.category ILIKE '%' || $2 || '%' OR COALESCE(cs.internal_category, '') ILIKE '%' || $2 || '%')
		)
		SELECT id, item_type, name, category, vendor_id, vendor_name, unit, indicative_price, currency, match_reason
		FROM (
			SELECT * FROM material_matches
			UNION ALL
			SELECT * FROM service_matches
		) matches
		ORDER BY created_at DESC
		LIMIT $3
	`, search, category, input.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	recommendations := make([]CatalogRecommendation, 0)
	for rows.Next() {
		var item CatalogRecommendation
		var unit pgtype.Text
		var price pgtype.Numeric
		var currency pgtype.Text
		if err := rows.Scan(
			&item.ID,
			&item.ItemType,
			&item.Name,
			&item.Category,
			&item.VendorID,
			&item.VendorName,
			&unit,
			&price,
			&currency,
			&item.MatchReason,
		); err != nil {
			return nil, err
		}
		item.Unit = textPtr(unit)
		item.IndicativePrice = numericPtr(price)
		item.Currency = textPtr(currency)
		recommendations = append(recommendations, item)
	}
	return recommendations, rows.Err()
}

func (r *repository) FindSupplierRecommendations(ctx context.Context, input RecommendationInput) ([]SupplierRecommendation, error) {
	category := strings.TrimSpace(input.Category)
	search := strings.TrimSpace(input.Query)
	rows, err := r.db.Query(ctx, `
		SELECT DISTINCT
			v.id,
			v.vendor_name,
			v.status,
			v.risk_score::numeric,
			v.risk_level,
			CASE
				WHEN v.status = 'preferred' THEN 'preferred supplier'
				WHEN cm.category ILIKE '%' || $1 || '%' OR cs.category ILIKE '%' || $1 || '%' THEN 'category coverage'
				ELSE 'qualified supplier'
			END AS match_reason
		FROM vendors v
		LEFT JOIN catalog_materials cm ON cm.vendor_id = v.id AND cm.status = 'approved'
		LEFT JOIN catalog_services cs ON cs.vendor_id = v.id AND cs.status = 'approved'
		WHERE v.status IN ('registered', 'qualified', 'preferred')
			AND COALESCE(v.risk_level, 'low') NOT IN ('restricted', 'high')
			AND (
				$1 = ''
				OR cm.category ILIKE '%' || $1 || '%'
				OR cs.category ILIKE '%' || $1 || '%'
				OR v.vendor_name ILIKE '%' || $2 || '%'
			)
		ORDER BY
			CASE v.status WHEN 'preferred' THEN 0 WHEN 'qualified' THEN 1 ELSE 2 END,
			v.vendor_name
		LIMIT $3
	`, category, search, input.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	recommendations := make([]SupplierRecommendation, 0)
	for rows.Next() {
		var supplier SupplierRecommendation
		var riskScore pgtype.Numeric
		var riskLevel pgtype.Text
		if err := rows.Scan(
			&supplier.ID,
			&supplier.VendorName,
			&supplier.Status,
			&riskScore,
			&riskLevel,
			&supplier.MatchReason,
		); err != nil {
			return nil, err
		}
		supplier.RiskScore = numericPtr(riskScore)
		supplier.RiskLevel = textPtr(riskLevel)
		recommendations = append(recommendations, supplier)
	}
	return recommendations, rows.Err()
}

func (r *repository) findSimilarPurchaseRequests(ctx context.Context, projectID *uuid.UUID, title string) ([]DuplicateMatch, error) {
	projectClause := ""
	args := []interface{}{title}
	if projectID != nil {
		projectClause = "AND project_id = $2"
		args = append(args, *projectID)
	}

	query := fmt.Sprintf(`
		SELECT id, 'purchase_request' AS source_type, pr_number, title, status, created_at
		FROM purchase_requests
		WHERE created_at >= NOW() - INTERVAL '120 days'
			AND (
				lower(title) = lower($1)
				OR title ILIKE '%%' || $1 || '%%'
				OR $1 ILIKE '%%' || title || '%%'
			)
			%s
		ORDER BY created_at DESC
		LIMIT 5
	`, projectClause)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	matches := make([]DuplicateMatch, 0)
	for rows.Next() {
		var match DuplicateMatch
		if err := rows.Scan(&match.ID, &match.SourceType, &match.ReferenceNumber, &match.Title, &match.Status, &match.CreatedAt); err != nil {
			return nil, err
		}
		match.SimilarityReason = "Similar purchase request in the last 120 days"
		matches = append(matches, match)
	}
	return matches, rows.Err()
}

type rowScanner interface {
	Scan(dest ...interface{}) error
}

func scanRequest(row rowScanner) (*requestRecord, error) {
	var record requestRecord
	var projectID pgtype.UUID
	var wbsID pgtype.UUID
	var costCodeID pgtype.UUID
	var budgetLineID pgtype.UUID
	var category pgtype.Text
	var description pgtype.Text
	var matchedPackageID pgtype.UUID
	var duplicateOf pgtype.UUID
	var submittedAt pgtype.Timestamptz
	var convertedPRID pgtype.UUID
	var estimated pgtype.Numeric

	err := row.Scan(
		&record.ID,
		&record.RequestNumber,
		&record.RequestType,
		&projectID,
		&wbsID,
		&costCodeID,
		&budgetLineID,
		&category,
		&record.Title,
		&description,
		&record.RequiredDate,
		&estimated,
		&record.Urgency,
		&record.AnswersJSON,
		&record.Status,
		&record.PolicyStatus,
		&record.PolicyResult,
		&matchedPackageID,
		&duplicateOf,
		&record.CreatedBy,
		&submittedAt,
		&convertedPRID,
		&record.CreatedAt,
		&record.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRequestNotFound
		}
		return nil, err
	}

	record.ProjectID = uuidPtr(projectID)
	record.WbsID = uuidPtr(wbsID)
	record.CostCodeID = uuidPtr(costCodeID)
	record.BudgetLineID = uuidPtr(budgetLineID)
	record.Category = textPtr(category)
	record.Description = textPtr(description)
	record.EstimatedAmount = numericToFloat64(estimated)
	record.MatchedPackageID = uuidPtr(matchedPackageID)
	record.DuplicateOf = uuidPtr(duplicateOf)
	record.ConvertedPRID = uuidPtr(convertedPRID)
	if submittedAt.Valid {
		t := submittedAt.Time
		record.SubmittedAt = &t
	}

	return &record, nil
}

func uuidPtr(value pgtype.UUID) *uuid.UUID {
	if !value.Valid {
		return nil
	}
	id := uuid.UUID(value.Bytes)
	return &id
}

func textPtr(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func numericPtr(value pgtype.Numeric) *float64 {
	if !value.Valid {
		return nil
	}
	converted := numericToFloat64(value)
	return &converted
}

func numericToFloat64(value pgtype.Numeric) float64 {
	if !value.Valid {
		return 0
	}
	converted, err := value.Float64Value()
	if err != nil || !converted.Valid {
		return 0
	}
	return converted.Float64
}
