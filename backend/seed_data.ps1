## E-Procurement Seed Data Script
## Creates sample data for all modules to populate the application

$baseUrl = "http://localhost:8080/api/v1"

function Api {
    param([string]$Method, [string]$Url, [string]$Body = $null, [string]$Token, [string]$Desc)
    $headers = @{ "Content-Type" = "application/json" }
    if ($Token) { $headers["Authorization"] = "Bearer $Token" }
    try {
        $params = @{ Uri = $Url; Method = $Method; Headers = $headers; ErrorAction = "Stop" }
        if ($Body) { $params["Body"] = [System.Text.Encoding]::UTF8.GetBytes($Body) }
        $r = Invoke-RestMethod @params
        if ($Desc) { Write-Host "  [OK] $Desc" -ForegroundColor Green }
        return $r
    } catch {
        $code = $_.Exception.Response.StatusCode.value__
        if ($code -eq 409) {
            if ($Desc) { Write-Host "  [SKIP] $Desc (already exists)" -ForegroundColor DarkYellow }
        } else {
            if ($Desc) { Write-Host "  [FAIL] $Desc - HTTP $code" -ForegroundColor Red }
            try { $err = $_.ErrorDetails.Message | ConvertFrom-Json; Write-Host "         $($err.error.message)" -ForegroundColor DarkRed } catch {}
        }
        return $null
    }
}

# ═══ LOGIN ═══
Write-Host "`n=== LOGIN ===" -ForegroundColor Cyan
$login = Api -Method POST -Url "$baseUrl/auth/login" -Body '{"email":"superadmin@eprocurement.local","password":"SuperAdmin@2026"}' -Desc "Login"
$token = $login.data.access_token
if (-not $token) { Write-Host "FATAL: Cannot login" -ForegroundColor Red; exit 1 }

# ═══ PROJECTS ═══
Write-Host "`n=== PROJECTS ===" -ForegroundColor Cyan

$p1 = Api -Method POST -Url "$baseUrl/projects" -Token $token -Desc "Project: Apartemen Jakarta" -Body (@{
    project_code = "PRJ2026001"; name = "Apartemen Mewah Jakarta Selatan"
    location = "Jakarta Selatan"; start_date = "2026-06-01"; end_date = "2028-12-31"; status = "active"
} | ConvertTo-Json)

$p2 = Api -Method POST -Url "$baseUrl/projects" -Token $token -Desc "Project: Perumahan Tangerang" -Body (@{
    project_code = "PRJ2026002"; name = "Perumahan Green Valley Tangerang"
    location = "Tangerang Selatan"; start_date = "2026-08-01"; end_date = "2027-12-31"; status = "active"
} | ConvertTo-Json)

$p3 = Api -Method POST -Url "$baseUrl/projects" -Token $token -Desc "Project: Office Tower BSD" -Body (@{
    project_code = "PRJ2026003"; name = "Office Tower BSD City"
    location = "BSD City, Tangerang"; start_date = "2026-10-01"; end_date = "2029-06-30"; status = "draft"
} | ConvertTo-Json)

$projectId = if ($p1) { $p1.data.id } else { $null }
$project2Id = if ($p2) { $p2.data.id } else { $null }

# ═══ BUDGETS ═══
Write-Host "`n=== BUDGETS ===" -ForegroundColor Cyan

if ($projectId) {
    Api -Method POST -Url "$baseUrl/budgets" -Token $token -Desc "Budget: Pondasi" -Body (@{
        project_id = $projectId; cost_code = "0101"; description = "Pekerjaan Struktur - Pondasi"
        allocated_amount = 50000000000; currency = "IDR"
    } | ConvertTo-Json)

    Api -Method POST -Url "$baseUrl/budgets" -Token $token -Desc "Budget: Kolom Balok" -Body (@{
        project_id = $projectId; cost_code = "0102"; description = "Pekerjaan Struktur - Kolom dan Balok"
        allocated_amount = 75000000000; currency = "IDR"
    } | ConvertTo-Json)

    Api -Method POST -Url "$baseUrl/budgets" -Token $token -Desc "Budget: MEP" -Body (@{
        project_id = $projectId; cost_code = "0201"; description = "Pekerjaan MEP - Elektrikal"
        allocated_amount = 30000000000; currency = "IDR"
    } | ConvertTo-Json)
}

# ═══ USERS ═══
Write-Host "`n=== USERS ===" -ForegroundColor Cyan

$users = @(
    @{ email = "ahmad.procurement@eprocurement.local"; password = "ProcStaff@2026"; first_name = "Ahmad"; last_name = "Hidayat"; user_type = "internal"; status = "active" },
    @{ email = "budi.pm@eprocurement.local"; password = "ProjectMgr@2026"; first_name = "Budi"; last_name = "Santoso"; user_type = "internal"; status = "active" },
    @{ email = "dewi.qs@eprocurement.local"; password = "QSurveyor@2026"; first_name = "Dewi"; last_name = "Lestari"; user_type = "internal"; status = "active" },
    @{ email = "eko.finance@eprocurement.local"; password = "Finance@2026"; first_name = "Eko"; last_name = "Prasetyo"; user_type = "internal"; status = "active" },
    @{ email = "fitri.evaluator@eprocurement.local"; password = "Evaluator@2026"; first_name = "Fitri"; last_name = "Rahayu"; user_type = "internal"; status = "active" }
)

foreach ($u in $users) {
    Api -Method POST -Url "$baseUrl/users" -Token $token -Desc "User: $($u.first_name) $($u.last_name)" -Body ($u | ConvertTo-Json)
}

# ═══ ROLES ═══
Write-Host "`n=== ROLES ===" -ForegroundColor Cyan

$roles = @(
    @{ name = "procurement_staff"; description = "Procurement Staff"; role_type = "internal" },
    @{ name = "project_manager"; description = "Project Manager"; role_type = "internal" },
    @{ name = "quantity_surveyor"; description = "Quantity Surveyor"; role_type = "internal" },
    @{ name = "finance_staff"; description = "Finance Staff"; role_type = "internal" },
    @{ name = "technical_evaluator"; description = "Technical Evaluator"; role_type = "internal" },
    @{ name = "director"; description = "Director / Approver"; role_type = "internal" },
    @{ name = "vendor_admin"; description = "Vendor Administrator"; role_type = "vendor" }
)

foreach ($r in $roles) {
    Api -Method POST -Url "$baseUrl/roles" -Token $token -Desc "Role: $($r.name)" -Body ($r | ConvertTo-Json)
}

# ═══ VENDORS ═══
Write-Host "`n=== VENDORS ===" -ForegroundColor Cyan

$vendors = @(
    @{ vendor_name = "PT Baja Konstruksi Indonesia"; company_email = "admin@bajakonstruksi.co.id"; entity_type = "PT"; npwp = "01.234.567.8-012.000"; registered_address = "Jl. Industri No. 45, Cikarang, Bekasi 17530" },
    @{ vendor_name = "PT Semen Nusantara"; company_email = "admin@semennusantara.co.id"; entity_type = "PT"; npwp = "02.345.678.9-013.000"; registered_address = "Jl. Raya Cibinong No. 12, Bogor 16911" },
    @{ vendor_name = "CV Mitra Elektrik"; company_email = "info@mitraelektrik.co.id"; entity_type = "CV"; npwp = "03.456.789.0-014.000"; registered_address = "Jl. Kebon Jeruk No. 88, Jakarta Barat" },
    @{ vendor_name = "PT Aluminium Perkasa"; company_email = "sales@alumperkasa.co.id"; entity_type = "PT"; npwp = "04.567.890.1-015.000"; registered_address = "Jl. Gatot Subroto Km 5, Tangerang" },
    @{ vendor_name = "PT Pipa Jaya Mandiri"; company_email = "info@pipajaya.co.id"; entity_type = "PT"; npwp = "05.678.901.2-016.000"; registered_address = "Jl. Raya Serang No. 100, Tangerang" }
)

$vendorIds = @()
foreach ($v in $vendors) {
    $vr = Api -Method POST -Url "$baseUrl/vendors/register" -Desc "Vendor: $($v.vendor_name)" -Body ($v | ConvertTo-Json)
    if ($vr) { $vendorIds += $vr.data.id }
}

# ═══ PROCUREMENT PLANS ═══
Write-Host "`n=== PROCUREMENT PLANS ===" -ForegroundColor Cyan

if ($projectId) {
    Api -Method POST -Url "$baseUrl/procurement-plans" -Token $token -Desc "Plan: Struktur Q3" -Body (@{
        project_id = $projectId; title = "Rencana Pengadaan Struktur Q3 2026"
        description = "Pengadaan material dan jasa untuk pekerjaan struktur pondasi dan kolom"
        fiscal_year = 2026; status = "draft"
    } | ConvertTo-Json)

    Api -Method POST -Url "$baseUrl/procurement-plans" -Token $token -Desc "Plan: MEP Q4" -Body (@{
        project_id = $projectId; title = "Rencana Pengadaan MEP Q4 2026"
        description = "Pengadaan material elektrikal dan mekanikal"
        fiscal_year = 2026; status = "draft"
    } | ConvertTo-Json)
}

# ═══ PURCHASE REQUESTS ═══
Write-Host "`n=== PURCHASE REQUESTS ===" -ForegroundColor Cyan

if ($projectId) {
    $pr1 = Api -Method POST -Url "$baseUrl/purchase-requests" -Token $token -Desc "PR: Besi Beton" -Body (@{
        project_id = $projectId; title = "Permintaan Besi Beton untuk Pondasi"
        description = "Kebutuhan besi beton D16 dan D19 untuk pekerjaan pondasi tower A"
        priority = "high"; required_date = "2026-07-15"; cost_code = "0101"
        line_items = @(
            @{ description = "Besi Beton D16"; specification = "SNI, panjang 12m"; quantity = 5000; unit = "batang"; estimated_unit_price = 125000 },
            @{ description = "Besi Beton D19"; specification = "SNI, panjang 12m"; quantity = 3000; unit = "batang"; estimated_unit_price = 175000 }
        )
    } | ConvertTo-Json -Depth 3)

    $pr2 = Api -Method POST -Url "$baseUrl/purchase-requests" -Token $token -Desc "PR: Semen" -Body (@{
        project_id = $projectId; title = "Permintaan Semen untuk Pengecoran"
        description = "Kebutuhan semen PCC untuk pengecoran lantai 1-5"
        priority = "medium"; required_date = "2026-08-01"; cost_code = "0101"
        line_items = @(
            @{ description = "Semen PCC 50kg"; specification = "SNI, merk tier-1"; quantity = 2000; unit = "sak"; estimated_unit_price = 65000 }
        )
    } | ConvertTo-Json -Depth 3)

    # Submit and approve first PR
    $prId = $pr1.data.id
    if ($prId) {
        Api -Method POST -Url "$baseUrl/purchase-requests/$prId/submit" -Token $token -Body '{}' -Desc "PR: Submit Besi Beton"
        Api -Method POST -Url "$baseUrl/purchase-requests/$prId/approve" -Token $token -Body '{}' -Desc "PR: Approve Besi Beton"
    }
}

# ═══ RFQ ═══
Write-Host "`n=== RFQ ===" -ForegroundColor Cyan

if ($projectId) {
    $rfq = Api -Method POST -Url "$baseUrl/rfqs" -Token $token -Desc "RFQ: Besi Beton" -Body (@{
        project_id = $projectId; title = "RFQ Besi Beton untuk Pondasi Tower A"
        description = "Pengadaan besi beton D16 dan D19 untuk pekerjaan pondasi"
        rfq_type = "open"; submission_deadline = "2026-07-01T17:00:00Z"; evaluation_method = "lowest_price"
        items = @(
            @{ description = "Besi Beton D16 SNI"; specification = "Diameter 16mm, panjang 12m"; quantity = 5000; unit = "batang" },
            @{ description = "Besi Beton D19 SNI"; specification = "Diameter 19mm, panjang 12m"; quantity = 3000; unit = "batang" }
        )
    } | ConvertTo-Json -Depth 3)

    $rfqId = $rfq.data.id
    if ($rfqId -and $vendorIds.Count -ge 2) {
        Api -Method POST -Url "$baseUrl/rfqs/$rfqId/vendors" -Token $token -Desc "RFQ: Invite vendors" -Body (@{
            vendor_ids = @($vendorIds[0], $vendorIds[1])
        } | ConvertTo-Json)

        Api -Method POST -Url "$baseUrl/rfqs/$rfqId/publish" -Token $token -Body '{}' -Desc "RFQ: Publish"
    }
}

# ═══ PURCHASE ORDERS ═══
Write-Host "`n=== PURCHASE ORDERS ===" -ForegroundColor Cyan

if ($projectId -and $vendorIds.Count -ge 1) {
    $po = Api -Method POST -Url "$baseUrl/purchase-orders" -Token $token -Desc "PO: Besi Beton" -Body (@{
        project_id = $projectId; vendor_id = $vendorIds[0]
        payment_terms = "Net 30"; warranty_period = 12; retention_percentage = 5
        delivery_schedule = "2 minggu setelah PO diterbitkan"
        line_items = @(
            @{ item_code = "BESID16"; description = "Besi Beton D16 SNI"; specification = "Diameter 16mm, panjang 12m"; quantity = 5000; unit = "batang"; unit_price = 120000; tax_rate = 11; delivery_date = "2026-07-15"; delivery_location = "Site Tower A" },
            @{ item_code = "BESID19"; description = "Besi Beton D19 SNI"; specification = "Diameter 19mm, panjang 12m"; quantity = 3000; unit = "batang"; unit_price = 170000; tax_rate = 11; delivery_date = "2026-07-20"; delivery_location = "Site Tower A" }
        )
    } | ConvertTo-Json -Depth 3)

    $poId = $po.data.id
    if ($poId) {
        Api -Method PATCH -Url "$baseUrl/purchase-orders/$poId/issue" -Token $token -Body '{"notes":"Issued for testing"}' -Desc "PO: Issue"
    }
}

# ═══ CONTRACTS ═══
Write-Host "`n=== CONTRACTS ===" -ForegroundColor Cyan

if ($projectId -and $vendorIds.Count -ge 1) {
    Api -Method POST -Url "$baseUrl/contracts" -Token $token -Desc "Contract: Besi Beton" -Body (@{
        project_id = $projectId; vendor_id = $vendorIds[0]
        title = "Kontrak Pengadaan Besi Beton Tower A"; contract_type = "supply"
        value = 1166000000; currency = "IDR"
        start_date = "2026-07-01"; end_date = "2026-12-31"
        payment_terms = "Progress payment per delivery"
        retention_percentage = 5; warranty_months = 12
    } | ConvertTo-Json)
}

if ($project2Id -and $vendorIds.Count -ge 2) {
    Api -Method POST -Url "$baseUrl/contracts" -Token $token -Desc "Contract: Semen" -Body (@{
        project_id = $project2Id; vendor_id = $vendorIds[1]
        title = "Kontrak Supply Semen Perumahan Green Valley"; contract_type = "supply"
        value = 500000000; currency = "IDR"
        start_date = "2026-09-01"; end_date = "2027-06-30"
        payment_terms = "COD per delivery"
        retention_percentage = 0; warranty_months = 6
    } | ConvertTo-Json)
}

# ═══ SUMMARY ═══
Write-Host "`n=========================================" -ForegroundColor White
Write-Host "  SEED DATA COMPLETE" -ForegroundColor Green
Write-Host "=========================================" -ForegroundColor White
Write-Host "  Projects: 3"
Write-Host "  Budgets: 3"
Write-Host "  Users: 5 + 1 superadmin"
Write-Host "  Roles: 7"
Write-Host "  Vendors: 5"
Write-Host "  Procurement Plans: 2"
Write-Host "  Purchase Requests: 2"
Write-Host "  RFQs: 1"
Write-Host "  Purchase Orders: 1"
Write-Host "  Contracts: 2"
Write-Host "========================================="
