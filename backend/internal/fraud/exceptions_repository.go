package fraud

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// exceptionRepository implements ExceptionRepository.
type exceptionRepository struct {
	queries *db.Queries
	dbtx    db.DBTX
}

// NewExceptionRepository creates a new exception repository.
func NewExceptionRepository(queries *db.Queries, dbtx db.DBTX) ExceptionRepository {
	return &exceptionRepository{queries: queries, dbtx: dbtx}
}

// ListExceptions returns paginated exceptions from fraud_flags.
func (r *exceptionRepository) ListExceptions(ctx context.Context, f ListExceptionsFilter) ([]ExceptionReport, int64, error) {
	baseQ := `SELECT id, flag_type, severity, object_type, object_id,
		description, evidence, status, detected_at FROM fraud_flags WHERE 1=1`
	countQ := `SELECT COUNT(*) FROM fraud_flags WHERE 1=1`
	var args []interface{}
	cond := ""
	idx := 1
	if f.ExceptionType != "" {
		cond += fmt.Sprintf(" AND flag_type = $%d", idx)
		args = append(args, f.ExceptionType)
		idx++
	}
	if f.Severity != "" {
		cond += fmt.Sprintf(" AND severity = $%d", idx)
		args = append(args, f.Severity)
		idx++
	}
	if f.EntityType != "" {
		cond += fmt.Sprintf(" AND object_type = $%d", idx)
		args = append(args, f.EntityType)
		idx++
	}
	if f.Status != "" {
		cond += fmt.Sprintf(" AND status = $%d", idx)
		args = append(args, f.Status)
		idx++
	}

	var total int64
	row := r.dbtx.QueryRow(ctx, countQ+cond, args...)
	if err := row.Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("counting exceptions: %w", err)
	}
	fullQ := baseQ + cond + fmt.Sprintf(" ORDER BY detected_at DESC LIMIT $%d OFFSET $%d", idx, idx+1)
	args = append(args, f.Limit, f.Offset)
	rows, err := r.dbtx.Query(ctx, fullQ, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("querying exceptions: %w", err)
	}
	defer rows.Close()
	var excs []ExceptionReport
	for rows.Next() {
		var exc ExceptionReport
		if err := rows.Scan(&exc.ID, &exc.ExceptionType, &exc.Severity, &exc.EntityType,
			&exc.EntityID, &exc.Description, &exc.Evidence, &exc.Status, &exc.DetectedAt); err != nil {
			return nil, 0, err
		}
		exc.EntityReference = extractReference(exc.Evidence)
		excs = append(excs, exc)
	}
	return excs, total, rows.Err()
}

func extractReference(evidence json.RawMessage) string {
	if evidence == nil {
		return ""
	}
	var ev map[string]interface{}
	if json.Unmarshal(evidence, &ev) != nil {
		return ""
	}
	details, _ := ev["details"].(map[string]interface{})
	if details == nil {
		return ""
	}
	for _, key := range []string{"rfq_number", "po_number", "pr_number", "invoice_number", "vendor_name"} {
		if v, ok := details[key].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

// GetExceptionByID retrieves a single exception by ID.
func (r *exceptionRepository) GetExceptionByID(ctx context.Context, id uuid.UUID) (*ExceptionReport, error) {
	q := `SELECT id, flag_type, severity, object_type, object_id,
		description, evidence, status, detected_at FROM fraud_flags WHERE id = $1`
	row := r.dbtx.QueryRow(ctx, q, id)
	var exc ExceptionReport
	err := row.Scan(&exc.ID, &exc.ExceptionType, &exc.Severity, &exc.EntityType,
		&exc.EntityID, &exc.Description, &exc.Evidence, &exc.Status, &exc.DetectedAt)
	if err != nil {
		return nil, err
	}
	exc.EntityReference = extractReference(exc.Evidence)
	return &exc, nil
}

// CreateException stores a new exception, skipping duplicates.
func (r *exceptionRepository) CreateException(ctx context.Context, exc ExceptionReport) error {
	exists, err := r.ExceptionExists(ctx, exc.ExceptionType, exc.EntityID)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	q := `INSERT INTO fraud_flags (id, flag_type, severity, object_type, object_id,
		vendor_id, description, evidence, status, detected_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`
	var vendorID pgtype.UUID
	if exc.EntityType == "vendor" {
		vendorID = pgtype.UUID{Bytes: exc.EntityID, Valid: true}
	}
	_, err = r.dbtx.Exec(ctx, q, exc.ID, exc.ExceptionType, exc.Severity,
		exc.EntityType, exc.EntityID, vendorID, exc.Description,
		exc.Evidence, exc.Status, exc.DetectedAt)
	return err
}

// ExceptionExists checks for duplicate open exceptions.
func (r *exceptionRepository) ExceptionExists(ctx context.Context, excType string, entityID uuid.UUID) (bool, error) {
	q := `SELECT COUNT(*) FROM fraud_flags WHERE flag_type=$1 AND object_id=$2 AND status IN ('open','investigating')`
	row := r.dbtx.QueryRow(ctx, q, excType, entityID)
	var c int64
	if err := row.Scan(&c); err != nil {
		return false, err
	}
	return c > 0, nil
}

// FindRFQsWithFewVendors detects RFQs with fewer vendors than minimum.
func (r *exceptionRepository) FindRFQsWithFewVendors(ctx context.Context) ([]ExcRFQFewVendorsRow, error) {
	q := `SELECT r.id, r.rfq_number, r.procurement_route, COUNT(rv.vendor_id)::int AS invited,
		CASE WHEN r.procurement_route='simple_rfq' THEN 2
			WHEN r.procurement_route IN ('competitive_rfq','technical_commercial_rfq','formal_tender','two_envelope_tender') THEN 3
			ELSE 1 END AS minimum
		FROM rfqs r LEFT JOIN rfq_vendors rv ON rv.rfq_id=r.id
		WHERE r.status IN ('published','closed','awarded') AND r.procurement_route NOT IN ('direct_appointment','emergency_purchase')
		GROUP BY r.id, r.rfq_number, r.procurement_route
		HAVING COUNT(rv.vendor_id) < CASE WHEN r.procurement_route='simple_rfq' THEN 2
			WHEN r.procurement_route IN ('competitive_rfq','technical_commercial_rfq','formal_tender','two_envelope_tender') THEN 3 ELSE 1 END`
	rows, err := r.dbtx.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ExcRFQFewVendorsRow
	for rows.Next() {
		var row ExcRFQFewVendorsRow
		if err := rows.Scan(&row.RfqUUID, &row.RFQNumber, &row.ProcurementRoute, &row.InvitedCount, &row.MinimumRequired); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// FindRFQsWithSingleBid detects RFQs with only one bid.
func (r *exceptionRepository) FindRFQsWithSingleBid(ctx context.Context) ([]ExcRFQSingleBidRow, error) {
	q := `SELECT r.id, r.rfq_number, (SELECT COUNT(*) FROM rfq_vendors rv WHERE rv.rfq_id=r.id)::int
		FROM rfqs r WHERE r.status IN ('closed','awarded')
		AND (SELECT COUNT(*) FROM bids b WHERE b.rfq_id=r.id AND b.status='submitted')=1`
	rows, err := r.dbtx.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ExcRFQSingleBidRow
	for rows.Next() {
		var row ExcRFQSingleBidRow
		if err := rows.Scan(&row.RfqUUID, &row.RFQNumber, &row.InvitedCount); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// FindDirectAppointmentsNoJust detects direct appointments without justification.
func (r *exceptionRepository) FindDirectAppointmentsNoJust(ctx context.Context) ([]ExcDirectNoJustRow, error) {
	q := `SELECT id, rfq_number FROM rfqs
		WHERE procurement_route='direct_appointment' AND status IN ('published','closed','awarded')
		AND (direct_appointment_justification IS NULL OR direct_appointment_justification='')`
	rows, err := r.dbtx.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ExcDirectNoJustRow
	for rows.Next() {
		var row ExcDirectNoJustRow
		if err := rows.Scan(&row.RfqUUID, &row.RFQNumber); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// FindPOsAfterWorkStart detects POs created after work start date.
func (r *exceptionRepository) FindPOsAfterWorkStart(ctx context.Context) ([]ExcPOAfterWorkRow, error) {
	q := `SELECT po.id, po.po_number, po.created_at, c.start_date,
		EXTRACT(DAY FROM po.created_at - c.start_date::timestamp)::int AS days_late
		FROM purchase_orders po JOIN contracts c ON c.vendor_id=po.vendor_id AND c.project_id=po.project_id
		WHERE c.start_date IS NOT NULL AND po.created_at::date > c.start_date AND po.status!='cancelled'`
	rows, err := r.dbtx.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ExcPOAfterWorkRow
	for rows.Next() {
		var row ExcPOAfterWorkRow
		var sd pgtype.Date
		if err := rows.Scan(&row.PoUUID, &row.PONumber, &row.POCreatedAt, &sd, &row.DaysLate); err != nil {
			return nil, err
		}
		if sd.Valid {
			row.WorkStartDate = sd.Time
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// FindPRsAfterInvoice detects PRs created after invoice date.
func (r *exceptionRepository) FindPRsAfterInvoice(ctx context.Context) ([]ExcPRAfterInvoiceRow, error) {
	q := `SELECT pr.id, pr.pr_number, pr.created_at, inv.invoice_number, inv.invoice_date
		FROM purchase_requests pr
		JOIN purchase_orders po ON po.project_id=pr.project_id AND po.budget_line_id=pr.budget_line_id
		JOIN invoices inv ON inv.po_id=po.id
		WHERE inv.invoice_date IS NOT NULL AND pr.created_at::date > inv.invoice_date AND pr.status!='cancelled'`
	rows, err := r.dbtx.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ExcPRAfterInvoiceRow
	for rows.Next() {
		var row ExcPRAfterInvoiceRow
		var invDate pgtype.Date
		if err := rows.Scan(&row.PrUUID, &row.PRNumber, &row.PRCreatedAt, &row.InvoiceNumber, &invDate); err != nil {
			return nil, err
		}
		if invDate.Valid {
			row.InvoiceDate = invDate.Time
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// FindPricesAboveBenchmark detects winning prices >15% above benchmark.
func (r *exceptionRepository) FindPricesAboveBenchmark(ctx context.Context) ([]ExcPriceAboveBenchRow, error) {
	q := `SELECT r.id, r.rfq_number, b.total_price::float8, pp.estimated_value::float8,
		((b.total_price::float8-pp.estimated_value::float8)/pp.estimated_value::float8*100) AS var_pct, v.vendor_name
		FROM rfqs r JOIN procurement_packages pp ON pp.id=r.package_id
		JOIN bids b ON b.rfq_id=r.id AND b.status='awarded'
		JOIN vendors v ON v.id=b.vendor_id
		WHERE pp.estimated_value>0 AND b.total_price IS NOT NULL AND b.total_price>0
		AND ((b.total_price::float8-pp.estimated_value::float8)/pp.estimated_value::float8*100)>15`
	rows, err := r.dbtx.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ExcPriceAboveBenchRow
	for rows.Next() {
		var row ExcPriceAboveBenchRow
		if err := rows.Scan(&row.RfqUUID, &row.RFQNumber, &row.WinningPrice, &row.BenchmarkPrice, &row.VariancePct, &row.VendorName); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// FindExpiredDocsAtInvitation detects vendors with expired docs at RFQ invitation.
func (r *exceptionRepository) FindExpiredDocsAtInvitation(ctx context.Context) ([]ExcExpiredDocsRow, error) {
	q := `SELECT v.id, v.vendor_name, r.id, r.rfq_number, vd.document_type, vd.expiry_date, rv.created_at::date
		FROM rfq_vendors rv JOIN rfqs r ON r.id=rv.rfq_id
		JOIN vendors v ON v.id=rv.vendor_id
		JOIN vendor_documents vd ON vd.vendor_id=v.id
		WHERE vd.expiry_date IS NOT NULL AND vd.expiry_date < rv.created_at::date
		AND r.status IN ('published','closed','awarded')`
	rows, err := r.dbtx.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ExcExpiredDocsRow
	for rows.Next() {
		var row ExcExpiredDocsRow
		var expiry, inv pgtype.Date
		if err := rows.Scan(&row.VendorID, &row.VendorName, &row.RfqUUID, &row.RFQNumber, &row.DocumentType, &expiry, &inv); err != nil {
			return nil, err
		}
		if expiry.Valid {
			row.ExpiryDate = expiry.Time
		}
		if inv.Valid {
			row.InvitationDate = inv.Time
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// FindInvoicesWithoutGRN detects invoices without matching GRN.
func (r *exceptionRepository) FindInvoicesWithoutGRN(ctx context.Context) ([]ExcInvoiceNoGRNRow, error) {
	q := `SELECT inv.id, inv.invoice_number, v.vendor_name, inv.value::float8, COALESCE(po.po_number,'')
		FROM invoices inv JOIN vendors v ON v.id=inv.vendor_id
		LEFT JOIN purchase_orders po ON po.id=inv.po_id
		WHERE inv.status NOT IN ('cancelled','rejected') AND inv.po_id IS NOT NULL
		AND NOT EXISTS (SELECT 1 FROM grns g WHERE g.po_id=inv.po_id)
		AND NOT EXISTS (SELECT 1 FROM progress_claims pc WHERE pc.contract_id=inv.contract_id AND pc.status='approved')`
	rows, err := r.dbtx.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ExcInvoiceNoGRNRow
	for rows.Next() {
		var row ExcInvoiceNoGRNRow
		if err := rows.Scan(&row.InvoiceUUID, &row.InvoiceNumber, &row.VendorName, &row.InvoiceValue, &row.PONumber); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}
