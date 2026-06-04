## E-Procurement End-to-End API Testing Script v2
## Tests all modules from upstream to downstream with correct request bodies

$baseUrl = "http://localhost:8080/api/v1"
$results = @()

function Test-Endpoint {
    param(
        [string]$Method,
        [string]$Url,
        [string]$Body = $null,
        [string]$Description,
        [string]$Token
    )
    
    $headers = @{ "Content-Type" = "application/json" }
    if ($Token) { $headers["Authorization"] = "Bearer $Token" }
    
    try {
        $params = @{
            Uri = $Url
            Method = $Method
            Headers = $headers
            ErrorAction = "Stop"
        }
        if ($Body) { $params["Body"] = [System.Text.Encoding]::UTF8.GetBytes($Body) }
        
        $response = Invoke-RestMethod @params
        $status = "OK"
        $detail = ""
        if ($response.success -eq $false) {
            $status = "FAIL"
            $detail = $response.error.message
        }
    } catch {
        $status = "ERROR"
        $statusCode = $_.Exception.Response.StatusCode.value__
        try {
            $reader = [System.IO.StreamReader]::new($_.Exception.Response.GetResponseStream())
            $errText = $reader.ReadToEnd()
            $reader.Close()
            $errBody = $errText | ConvertFrom-Json
            $detail = "HTTP $statusCode - $($errBody.error.message)"
        } catch {
            $detail = "HTTP $statusCode - $($_.Exception.Message)"
        }
        if ($statusCode -eq 409 -and (
            $Description -like "*Create*" -or
            $Description -like "*Register*"
        )) {
            $status = "OK"
            $detail = "Already exists; continuing idempotent run"
        }
        $response = $null
    }
    
    $script:results += [PSCustomObject]@{
        Module = $Description.Split(":")[0].Trim()
        Test = $Description
        Status = $status
        Detail = $detail
    }
    
    Write-Host "[$status] $Description $(if($detail){"- $detail"})" -ForegroundColor $(if($status -eq "OK"){"Green"}elseif($status -eq "FAIL"){"Yellow"}else{"Red"})
    
    return $response
}

# ═══════════════════════════════════════════════════════════════
# 1. AUTH - Login
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 1. AUTH ===" -ForegroundColor Cyan

$loginResp = Test-Endpoint -Method POST -Url "$baseUrl/auth/login" `
    -Body '{"email":"superadmin@eprocurement.local","password":"SuperAdmin@2026"}' `
    -Description "Auth: Login superadmin"

$token = $loginResp.data.access_token
if (-not $token) {
    Write-Host "FATAL: Cannot get auth token. Aborting." -ForegroundColor Red
    exit 1
}

# Test invalid login
Test-Endpoint -Method POST -Url "$baseUrl/auth/login" `
    -Body '{"email":"superadmin@eprocurement.local","password":"wrongpassword"}' `
    -Description "Auth: Login with wrong password (expect 401)"

# Test refresh token
$refreshBody = @{ refresh_token = $loginResp.data.refresh_token } | ConvertTo-Json
Test-Endpoint -Method POST -Url "$baseUrl/auth/refresh" `
    -Body $refreshBody `
    -Description "Auth: Refresh token"

# ═══════════════════════════════════════════════════════════════
# 2. PROJECTS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 2. PROJECTS ===" -ForegroundColor Cyan

$projectBody = @{
    project_code = "PRJ-2026-001"
    name = "Apartemen Mewah Jakarta Selatan"
    description = "Pembangunan apartemen 30 lantai di Jakarta Selatan"
    location = "Jakarta Selatan"
    start_date = "2026-06-01"
    end_date = "2028-12-31"
    total_budget = 500000000000
    currency = "IDR"
    status = "active"
} | ConvertTo-Json

$projectResp = Test-Endpoint -Method POST -Url "$baseUrl/projects" `
    -Body $projectBody -Token $token `
    -Description "Projects: Create project (Apartemen Jakarta)"

$projectId = $projectResp.data.id

# Create second project
$project2Body = @{
    project_code = "PRJ-2026-002"
    name = "Perumahan Green Valley Tangerang"
    description = "Pembangunan perumahan cluster 200 unit di Tangerang"
    location = "Tangerang"
    start_date = "2026-08-01"
    end_date = "2027-12-31"
    total_budget = 150000000000
    currency = "IDR"
    status = "planning"
} | ConvertTo-Json

$project2Resp = Test-Endpoint -Method POST -Url "$baseUrl/projects" `
    -Body $project2Body -Token $token `
    -Description "Projects: Create project (Perumahan Tangerang)"

$project2Id = $project2Resp.data.id

# List projects
Test-Endpoint -Method GET -Url "$baseUrl/projects" -Token $token `
    -Description "Projects: List projects"

# Get project detail
if ($projectId) {
    Test-Endpoint -Method GET -Url "$baseUrl/projects/$projectId" -Token $token `
        -Description "Projects: Get project detail"
}

# ═══════════════════════════════════════════════════════════════
# 3. BUDGETS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 3. BUDGETS ===" -ForegroundColor Cyan

if ($projectId) {
    $budgetBody = @{
        project_id = $projectId
        cost_code = "01.01"
        description = "Pekerjaan Struktur - Pondasi"
        allocated_amount = 50000000000
        currency = "IDR"
    } | ConvertTo-Json

    $budgetResp = Test-Endpoint -Method POST -Url "$baseUrl/budgets" `
        -Body $budgetBody -Token $token `
        -Description "Budgets: Create budget (Pondasi)"

    $budget2Body = @{
        project_id = $projectId
        cost_code = "01.02"
        description = "Pekerjaan Struktur - Kolom & Balok"
        allocated_amount = 75000000000
        currency = "IDR"
    } | ConvertTo-Json

    Test-Endpoint -Method POST -Url "$baseUrl/budgets" `
        -Body $budget2Body -Token $token `
        -Description "Budgets: Create budget (Kolom & Balok)"

    Test-Endpoint -Method GET -Url "$baseUrl/budgets?project_id=$projectId" -Token $token `
        -Description "Budgets: List budgets by project"
}

# ═══════════════════════════════════════════════════════════════
# 4. USERS & ROLES
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 4. USERS & ROLES ===" -ForegroundColor Cyan

Test-Endpoint -Method GET -Url "$baseUrl/users" -Token $token `
    -Description "Users: List users"

# Create procurement staff
$userBody = @{
    email = "ahmad.procurement@eprocurement.local"
    password = "ProcStaff@2026"
    first_name = "Ahmad"
    last_name = "Procurement"
    user_type = "internal"
    status = "active"
} | ConvertTo-Json

$userResp = Test-Endpoint -Method POST -Url "$baseUrl/users" `
    -Body $userBody -Token $token `
    -Description "Users: Create user (Ahmad Procurement)"

$procUserId = $userResp.data.id

# Create project manager
$pmBody = @{
    email = "budi.pm@eprocurement.local"
    password = "ProjectMgr@2026"
    first_name = "Budi"
    last_name = "Santoso"
    user_type = "internal"
    status = "active"
} | ConvertTo-Json

$pmResp = Test-Endpoint -Method POST -Url "$baseUrl/users" `
    -Body $pmBody -Token $token `
    -Description "Users: Create user (Budi PM)"

# List roles
Test-Endpoint -Method GET -Url "$baseUrl/roles" -Token $token `
    -Description "Users: List roles"

# Create roles
$roleBody = @{
    name = "procurement_staff"
    description = "Procurement Staff - can create PRs and RFQs"
    role_type = "internal"
} | ConvertTo-Json

$roleResp = Test-Endpoint -Method POST -Url "$baseUrl/roles" `
    -Body $roleBody -Token $token `
    -Description "Users: Create role (procurement_staff)"

$procRoleId = $roleResp.data.id

$pmRoleBody = @{
    name = "project_manager"
    description = "Project Manager - can approve PRs and manage projects"
    role_type = "internal"
} | ConvertTo-Json

$pmRoleResp = Test-Endpoint -Method POST -Url "$baseUrl/roles" `
    -Body $pmRoleBody -Token $token `
    -Description "Users: Create role (project_manager)"

# Assign roles
if ($procUserId -and $procRoleId) {
    $assignBody = @{ user_id = $procUserId; role_id = $procRoleId } | ConvertTo-Json
    Test-Endpoint -Method POST -Url "$baseUrl/roles/assign" `
        -Body $assignBody -Token $token `
        -Description "Users: Assign procurement_staff role"
}

# ═══════════════════════════════════════════════════════════════
# 5. VENDORS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 5. VENDORS ===" -ForegroundColor Cyan

# Register vendor (correct fields)
$vendorBody = @{
    vendor_name = "PT Baja Konstruksi Indonesia"
    company_email = "admin@bajakonstruksi.co.id"
    entity_type = "PT"
    npwp = "01.234.567.8-012.000"
    registered_address = "Jl. Industri No. 45, Cikarang, Bekasi 17530"
} | ConvertTo-Json

$vendorResp = Test-Endpoint -Method POST -Url "$baseUrl/vendors/register" `
    -Body $vendorBody `
    -Description "Vendors: Register (PT Baja Konstruksi)"

$vendorId = $vendorResp.data.id

# Register second vendor
$vendor2Body = @{
    vendor_name = "PT Semen Nusantara"
    company_email = "admin@semennusantara.co.id"
    entity_type = "PT"
    npwp = "02.345.678.9-013.000"
    registered_address = "Jl. Raya Cibinong No. 12, Bogor 16911"
} | ConvertTo-Json

$vendor2Resp = Test-Endpoint -Method POST -Url "$baseUrl/vendors/register" `
    -Body $vendor2Body `
    -Description "Vendors: Register (PT Semen Nusantara)"

$vendor2Id = $vendor2Resp.data.id

# Register third vendor
$vendor3Body = @{
    vendor_name = "CV Mitra Elektrik"
    company_email = "info@mitraelektrik.co.id"
    entity_type = "CV"
    npwp = "03.456.789.0-014.000"
    registered_address = "Jl. Kebon Jeruk No. 88, Jakarta Barat"
} | ConvertTo-Json

$vendor3Resp = Test-Endpoint -Method POST -Url "$baseUrl/vendors/register" `
    -Body $vendor3Body `
    -Description "Vendors: Register (CV Mitra Elektrik)"

$vendor3Id = $vendor3Resp.data.id

# Get vendor detail
if ($vendorId) {
    Test-Endpoint -Method GET -Url "$baseUrl/vendors/$vendorId" -Token $token `
        -Description "Vendors: Get vendor detail"
}

# ═══════════════════════════════════════════════════════════════
# 6. PROCUREMENT PLANS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 6. PROCUREMENT PLANS ===" -ForegroundColor Cyan

if ($projectId) {
    $planBody = @{
        project_id = $projectId
        title = "Rencana Pengadaan Struktur Q3 2026"
        description = "Pengadaan material dan jasa untuk pekerjaan struktur"
        fiscal_year = 2026
        status = "draft"
    } | ConvertTo-Json

    $planResp = Test-Endpoint -Method POST -Url "$baseUrl/procurement-plans" `
        -Body $planBody -Token $token `
        -Description "Procurement Plans: Create plan"

    $planId = $planResp.data.id

    Test-Endpoint -Method GET -Url "$baseUrl/procurement-plans" -Token $token `
        -Description "Procurement Plans: List plans"

    if ($planId) {
        Test-Endpoint -Method GET -Url "$baseUrl/procurement-plans/$planId" -Token $token `
            -Description "Procurement Plans: Get plan detail"
    }
}

# ═══════════════════════════════════════════════════════════════
# 7. PURCHASE REQUESTS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 7. PURCHASE REQUESTS ===" -ForegroundColor Cyan

if ($projectId) {
    $prBody = @{
        project_id = $projectId
        title = "Permintaan Besi Beton untuk Pondasi"
        description = "Kebutuhan besi beton D16 dan D19 untuk pekerjaan pondasi tower A"
        priority = "high"
        required_date = "2026-07-15"
        cost_code = "01.01"
        line_items = @(
            @{
                description = "Besi Beton D16"
                specification = "SNI, panjang 12m"
                quantity = 5000
                unit = "batang"
                estimated_unit_price = 125000
            },
            @{
                description = "Besi Beton D19"
                specification = "SNI, panjang 12m"
                quantity = 3000
                unit = "batang"
                estimated_unit_price = 175000
            }
        )
    } | ConvertTo-Json -Depth 3

    $prResp = Test-Endpoint -Method POST -Url "$baseUrl/purchase-requests" `
        -Body $prBody -Token $token `
        -Description "Purchase Requests: Create PR"

    $prId = $prResp.data.id

    if ($prId) {
        Test-Endpoint -Method GET -Url "$baseUrl/purchase-requests/$prId" -Token $token `
            -Description "Purchase Requests: Get PR detail"

        Test-Endpoint -Method POST -Url "$baseUrl/purchase-requests/$prId/submit" `
            -Token $token -Body '{}' `
            -Description "Purchase Requests: Submit PR"

        Test-Endpoint -Method POST -Url "$baseUrl/purchase-requests/$prId/approve" `
            -Token $token -Body '{}' `
            -Description "Purchase Requests: Approve PR"
    }
}

# ═══════════════════════════════════════════════════════════════
# 8. RFQ & TENDERS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 8. RFQ & TENDERS ===" -ForegroundColor Cyan

if ($projectId) {
    $rfqBody = @{
        project_id = $projectId
        title = "RFQ Besi Beton untuk Pondasi Tower A"
        description = "Pengadaan besi beton D16 dan D19 untuk pekerjaan pondasi"
        rfq_type = "open"
        submission_deadline = "2026-07-01T17:00:00Z"
        evaluation_method = "lowest_price"
        items = @(
            @{
                description = "Besi Beton D16 SNI"
                specification = "Diameter 16mm, panjang 12m, SNI certified"
                quantity = 5000
                unit = "batang"
            },
            @{
                description = "Besi Beton D19 SNI"
                specification = "Diameter 19mm, panjang 12m, SNI certified"
                quantity = 3000
                unit = "batang"
            }
        )
    } | ConvertTo-Json -Depth 3

    $rfqResp = Test-Endpoint -Method POST -Url "$baseUrl/rfqs" `
        -Body $rfqBody -Token $token `
        -Description "RFQ: Create RFQ"

    $rfqId = $rfqResp.data.id

    if ($rfqId -and $vendorId) {
        $inviteBody = @{ vendor_ids = @($vendorId, $vendor2Id) } | ConvertTo-Json
        Test-Endpoint -Method POST -Url "$baseUrl/rfqs/$rfqId/vendors" `
            -Body $inviteBody -Token $token `
            -Description "RFQ: Invite vendors"

        Test-Endpoint -Method POST -Url "$baseUrl/rfqs/$rfqId/publish" `
            -Token $token -Body '{}' `
            -Description "RFQ: Publish RFQ"

        Test-Endpoint -Method GET -Url "$baseUrl/rfqs/$rfqId/items" -Token $token `
            -Description "RFQ: Get RFQ items"
    }
}

# ═══════════════════════════════════════════════════════════════
# 9. PURCHASE ORDERS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 9. PURCHASE ORDERS ===" -ForegroundColor Cyan

Test-Endpoint -Method GET -Url "$baseUrl/purchase-orders" -Token $token `
    -Description "Purchase Orders: List POs"

if ($projectId -and $vendorId) {
    $poBody = @{
        project_id = $projectId
        vendor_id = $vendorId
        payment_terms = "Net 30"
        warranty_period = 12
        retention_percentage = 5
        delivery_schedule = "2 minggu setelah PO diterbitkan"
        line_items = @(
            @{
                item_code = "BESI-D16"
                description = "Besi Beton D16 SNI"
                specification = "Diameter 16mm, panjang 12m"
                quantity = 5000
                unit = "batang"
                unit_price = 120000
                tax_rate = 11
                delivery_date = "2026-07-15"
                delivery_location = "Site Tower A, Jakarta Selatan"
            },
            @{
                item_code = "BESI-D19"
                description = "Besi Beton D19 SNI"
                specification = "Diameter 19mm, panjang 12m"
                quantity = 3000
                unit = "batang"
                unit_price = 170000
                tax_rate = 11
                delivery_date = "2026-07-20"
                delivery_location = "Site Tower A, Jakarta Selatan"
            }
        )
    } | ConvertTo-Json -Depth 3

    $poResp = Test-Endpoint -Method POST -Url "$baseUrl/purchase-orders" `
        -Body $poBody -Token $token `
        -Description "Purchase Orders: Create PO"

    $poId = $poResp.data.id

    if ($poId) {
        Test-Endpoint -Method GET -Url "$baseUrl/purchase-orders/$poId" -Token $token `
            -Description "Purchase Orders: Get PO detail"

        Test-Endpoint -Method PATCH -Url "$baseUrl/purchase-orders/$poId/issue" `
            -Body '{"notes":"Issued by superadmin for testing"}' -Token $token `
            -Description "Purchase Orders: Issue PO"
    }
}

# ═══════════════════════════════════════════════════════════════
# 10. CONTRACTS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 10. CONTRACTS ===" -ForegroundColor Cyan

Test-Endpoint -Method GET -Url "$baseUrl/contracts" -Token $token `
    -Description "Contracts: List contracts"

if ($projectId -and $vendorId) {
    $contractBody = @{
        project_id = $projectId
        vendor_id = $vendorId
        title = "Kontrak Pengadaan Besi Beton Tower A"
        contract_type = "supply"
        value = 600000000
        currency = "IDR"
        start_date = "2026-07-01"
        end_date = "2026-12-31"
        payment_terms = "Progress payment per delivery"
        retention_percentage = 5
        warranty_months = 12
    } | ConvertTo-Json

    $contractResp = Test-Endpoint -Method POST -Url "$baseUrl/contracts" `
        -Body $contractBody -Token $token `
        -Description "Contracts: Create contract"

    $contractId = $contractResp.data.id

    if ($contractId) {
        Test-Endpoint -Method GET -Url "$baseUrl/contracts/$contractId" -Token $token `
            -Description "Contracts: Get contract detail"
    }
}

# ═══════════════════════════════════════════════════════════════
# 11. APPROVALS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 11. APPROVALS ===" -ForegroundColor Cyan

Test-Endpoint -Method GET -Url "$baseUrl/approvals/pending" -Token $token `
    -Description "Approvals: List pending"

# ═══════════════════════════════════════════════════════════════
# 12. NOTIFICATIONS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 12. NOTIFICATIONS ===" -ForegroundColor Cyan

Test-Endpoint -Method GET -Url "$baseUrl/notifications" -Token $token `
    -Description "Notifications: List notifications"

Test-Endpoint -Method GET -Url "$baseUrl/notifications/preferences" -Token $token `
    -Description "Notifications: Get preferences"

# ═══════════════════════════════════════════════════════════════
# 13. REPORTS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 13. REPORTS ===" -ForegroundColor Cyan

Test-Endpoint -Method GET -Url "$baseUrl/reports/operational" -Token $token `
    -Description "Reports: Operational dashboard"

Test-Endpoint -Method GET -Url "$baseUrl/reports/executive" -Token $token `
    -Description "Reports: Executive dashboard"

# ═══════════════════════════════════════════════════════════════
# 14. FRAUD
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 14. FRAUD ===" -ForegroundColor Cyan

Test-Endpoint -Method GET -Url "$baseUrl/fraud/flags" -Token $token `
    -Description "Fraud: List fraud flags"

Test-Endpoint -Method GET -Url "$baseUrl/fraud/exceptions" -Token $token `
    -Description "Fraud: List exceptions"

# ═══════════════════════════════════════════════════════════════
# SUMMARY
# ═══════════════════════════════════════════════════════════════
Write-Host "`n`n=========================================" -ForegroundColor White
Write-Host "  TEST RESULTS SUMMARY" -ForegroundColor White
Write-Host "=========================================" -ForegroundColor White

$okCount = ($results | Where-Object { $_.Status -eq "OK" }).Count
$failCount = ($results | Where-Object { $_.Status -eq "FAIL" }).Count
$errorCount = ($results | Where-Object { $_.Status -eq "ERROR" }).Count
$totalCount = $results.Count

Write-Host "Total: $totalCount | OK: $okCount | FAIL: $failCount | ERROR: $errorCount`n" -ForegroundColor White

# Show errors
$errors = $results | Where-Object { $_.Status -ne "OK" }
if ($errors.Count -gt 0) {
    Write-Host "ISSUES:" -ForegroundColor Yellow
    $errors | ForEach-Object {
        Write-Host "  [$($_.Status)] $($_.Test)" -ForegroundColor $(if($_.Status -eq "FAIL"){"Yellow"}else{"Red"}) -NoNewline
        Write-Host " - $($_.Detail)" -ForegroundColor Gray
    }
}

Write-Host "`nOK Tests:" -ForegroundColor Green
$results | Where-Object { $_.Status -eq "OK" } | ForEach-Object {
    Write-Host "  [OK] $($_.Test)" -ForegroundColor Green
}

# Save results
$results | ConvertTo-Json -Depth 3 | Out-File -FilePath "test_results_v2.json" -Encoding UTF8
Write-Host "`nResults saved to test_results_v2.json"
