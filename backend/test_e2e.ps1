## E-Procurement End-to-End API Testing Script
## Tests all modules from upstream to downstream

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
        if ($Body) { $params["Body"] = $Body }
        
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
            $errBody = $_.ErrorDetails.Message | ConvertFrom-Json
            $detail = "HTTP $statusCode - $($errBody.error.message)"
        } catch {
            $detail = "HTTP $statusCode - $($_.Exception.Message)"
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

# ═══════════════════════════════════════════════════════════════
# 2. PROJECTS - Create project, WBS, cost codes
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
    -Description "Projects: Create project"

$projectId = $projectResp.data.id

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

    Test-Endpoint -Method POST -Url "$baseUrl/budgets" `
        -Body $budgetBody -Token $token `
        -Description "Budgets: Create budget line"

    Test-Endpoint -Method GET -Url "$baseUrl/budgets?project_id=$projectId" -Token $token `
        -Description "Budgets: List budgets by project"
}

# ═══════════════════════════════════════════════════════════════
# 4. USERS & ROLES
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 4. USERS & ROLES ===" -ForegroundColor Cyan

# List users
Test-Endpoint -Method GET -Url "$baseUrl/users" -Token $token `
    -Description "Users: List users"

# Create a procurement staff user
$userBody = @{
    email = "procurement.staff@eprocurement.local"
    password = "ProcStaff@2026"
    first_name = "Ahmad"
    last_name = "Procurement"
    user_type = "internal"
    status = "active"
} | ConvertTo-Json

$userResp = Test-Endpoint -Method POST -Url "$baseUrl/users" `
    -Body $userBody -Token $token `
    -Description "Users: Create procurement staff"

$procUserId = $userResp.data.id

# List roles
$rolesResp = Test-Endpoint -Method GET -Url "$baseUrl/roles" -Token $token `
    -Description "Users: List roles"

# Create procurement_staff role
$roleBody = @{
    name = "procurement_staff"
    description = "Procurement Staff - can create PRs and RFQs"
    role_type = "internal"
} | ConvertTo-Json

$roleResp = Test-Endpoint -Method POST -Url "$baseUrl/roles" `
    -Body $roleBody -Token $token `
    -Description "Users: Create procurement_staff role"

$procRoleId = $roleResp.data.id

# Assign role to user
if ($procUserId -and $procRoleId) {
    $assignBody = @{
        user_id = $procUserId
        role_id = $procRoleId
    } | ConvertTo-Json

    Test-Endpoint -Method POST -Url "$baseUrl/roles/assign" `
        -Body $assignBody -Token $token `
        -Description "Users: Assign role to user"
}

# ═══════════════════════════════════════════════════════════════
# 5. VENDORS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 5. VENDORS ===" -ForegroundColor Cyan

# Register vendor
$vendorBody = @{
    vendor_name = "PT Baja Konstruksi Indonesia"
    email = "admin@bajakonstruksi.co.id"
    password = "VendorBaja@2026"
    contact_person = "Budi Santoso"
    phone = "+6281234567890"
    address = "Jl. Industri No. 45, Cikarang, Bekasi"
    city = "Bekasi"
    province = "Jawa Barat"
    postal_code = "17530"
    npwp = "01.234.567.8-012.000"
    business_type = "contractor"
    classification = "construction"
} | ConvertTo-Json

$vendorResp = Test-Endpoint -Method POST -Url "$baseUrl/vendors/register" `
    -Body $vendorBody `
    -Description "Vendors: Register vendor (PT Baja Konstruksi)"

$vendorId = $vendorResp.data.id

# Register second vendor
$vendor2Body = @{
    vendor_name = "PT Semen Nusantara"
    email = "admin@semennusantara.co.id"
    password = "VendorSemen@2026"
    contact_person = "Dewi Lestari"
    phone = "+6281298765432"
    address = "Jl. Raya Cibinong No. 12, Bogor"
    city = "Bogor"
    province = "Jawa Barat"
    postal_code = "16911"
    npwp = "02.345.678.9-013.000"
    business_type = "supplier"
    classification = "materials"
} | ConvertTo-Json

$vendor2Resp = Test-Endpoint -Method POST -Url "$baseUrl/vendors/register" `
    -Body $vendor2Body `
    -Description "Vendors: Register vendor (PT Semen Nusantara)"

$vendor2Id = $vendor2Resp.data.id

# List vendors
Test-Endpoint -Method GET -Url "$baseUrl/vendors" -Token $token `
    -Description "Vendors: List vendors"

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

    # List PRs
    Test-Endpoint -Method GET -Url "$baseUrl/purchase-requests" -Token $token `
        -Description "Purchase Requests: List PRs"

    # Get PR detail
    if ($prId) {
        Test-Endpoint -Method GET -Url "$baseUrl/purchase-requests/$prId" -Token $token `
            -Description "Purchase Requests: Get PR detail"

        # Submit PR
        Test-Endpoint -Method POST -Url "$baseUrl/purchase-requests/$prId/submit" `
            -Token $token `
            -Description "Purchase Requests: Submit PR for approval"

        # Approve PR
        Test-Endpoint -Method POST -Url "$baseUrl/purchase-requests/$prId/approve" `
            -Token $token `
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

    # Invite vendors
    if ($rfqId -and $vendorId) {
        $inviteBody = @{
            vendor_ids = @($vendorId)
        } | ConvertTo-Json

        Test-Endpoint -Method POST -Url "$baseUrl/rfqs/$rfqId/vendors" `
            -Body $inviteBody -Token $token `
            -Description "RFQ: Invite vendor to RFQ"
    }

    # Publish RFQ
    if ($rfqId) {
        Test-Endpoint -Method POST -Url "$baseUrl/rfqs/$rfqId/publish" `
            -Token $token `
            -Description "RFQ: Publish RFQ"

        # Get RFQ items
        Test-Endpoint -Method GET -Url "$baseUrl/rfqs/$rfqId/items" -Token $token `
            -Description "RFQ: Get RFQ items"
    }
}

# ═══════════════════════════════════════════════════════════════
# 9. BIDS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 9. BIDS ===" -ForegroundColor Cyan

if ($rfqId -and $vendorId) {
    $bidBody = @{
        rfq_id = $rfqId
        vendor_id = $vendorId
        items = @(
            @{
                rfq_item_id = "placeholder"
                unit_price = 120000
                quantity = 5000
                notes = "Harga sudah termasuk pengiriman"
            }
        )
        validity_period = 30
        delivery_time = "14 hari kerja"
        payment_terms = "30 hari setelah pengiriman"
        notes = "Harga berlaku untuk pembelian minimal 1000 batang"
    } | ConvertTo-Json -Depth 3

    Test-Endpoint -Method POST -Url "$baseUrl/bids" `
        -Body $bidBody -Token $token `
        -Description "Bids: Submit bid"
}

# ═══════════════════════════════════════════════════════════════
# 10. EVALUATION
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 10. EVALUATION ===" -ForegroundColor Cyan

if ($rfqId) {
    Test-Endpoint -Method GET -Url "$baseUrl/evaluations?rfq_id=$rfqId" -Token $token `
        -Description "Evaluation: Get evaluations for RFQ"
}

# ═══════════════════════════════════════════════════════════════
# 11. APPROVAL WORKFLOWS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 11. APPROVALS ===" -ForegroundColor Cyan

Test-Endpoint -Method GET -Url "$baseUrl/approvals/pending" -Token $token `
    -Description "Approvals: List pending approvals"

Test-Endpoint -Method GET -Url "$baseUrl/approvals/history" -Token $token `
    -Description "Approvals: List approval history"

# ═══════════════════════════════════════════════════════════════
# 12. PURCHASE ORDERS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 12. PURCHASE ORDERS ===" -ForegroundColor Cyan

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
            -Body '{"notes":"Issued by superadmin"}' -Token $token `
            -Description "Purchase Orders: Issue PO"
    }
}

# ═══════════════════════════════════════════════════════════════
# 13. CONTRACTS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 13. CONTRACTS ===" -ForegroundColor Cyan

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
# 14. DELIVERY & GRN
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 14. DELIVERY & GRN ===" -ForegroundColor Cyan

Test-Endpoint -Method GET -Url "$baseUrl/grn" -Token $token `
    -Description "Delivery: List GRNs"

Test-Endpoint -Method GET -Url "$baseUrl/progress-claims" -Token $token `
    -Description "Delivery: List progress claims"

# ═══════════════════════════════════════════════════════════════
# 15. INVOICES
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 15. INVOICES ===" -ForegroundColor Cyan

Test-Endpoint -Method GET -Url "$baseUrl/invoices" -Token $token `
    -Description "Invoices: List invoices"

# ═══════════════════════════════════════════════════════════════
# 16. NOTIFICATIONS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 16. NOTIFICATIONS ===" -ForegroundColor Cyan

Test-Endpoint -Method GET -Url "$baseUrl/notifications" -Token $token `
    -Description "Notifications: List notifications"

Test-Endpoint -Method GET -Url "$baseUrl/notifications/preferences" -Token $token `
    -Description "Notifications: Get preferences"

# ═══════════════════════════════════════════════════════════════
# 17. AUDIT LOG
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 17. AUDIT LOG ===" -ForegroundColor Cyan

Test-Endpoint -Method GET -Url "$baseUrl/audit" -Token $token `
    -Description "Audit: List audit logs"

# ═══════════════════════════════════════════════════════════════
# 18. REPORTS & DASHBOARDS
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 18. REPORTS ===" -ForegroundColor Cyan

Test-Endpoint -Method GET -Url "$baseUrl/reports/operational" -Token $token `
    -Description "Reports: Operational dashboard"

Test-Endpoint -Method GET -Url "$baseUrl/reports/executive" -Token $token `
    -Description "Reports: Executive dashboard"

# ═══════════════════════════════════════════════════════════════
# 19. FRAUD DETECTION
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 19. FRAUD ===" -ForegroundColor Cyan

Test-Endpoint -Method GET -Url "$baseUrl/fraud/flags" -Token $token `
    -Description "Fraud: List fraud flags"

Test-Endpoint -Method GET -Url "$baseUrl/fraud/exceptions" -Token $token `
    -Description "Fraud: List exception reports"

# ═══════════════════════════════════════════════════════════════
# 20. CATALOG
# ═══════════════════════════════════════════════════════════════
Write-Host "`n=== 20. CATALOG ===" -ForegroundColor Cyan

Test-Endpoint -Method GET -Url "$baseUrl/catalog" -Token $token `
    -Description "Catalog: List catalog items"

# ═══════════════════════════════════════════════════════════════
# SUMMARY
# ═══════════════════════════════════════════════════════════════
Write-Host "`n`n═══════════════════════════════════════════" -ForegroundColor White
Write-Host "  TEST RESULTS SUMMARY" -ForegroundColor White
Write-Host "═══════════════════════════════════════════" -ForegroundColor White

$okCount = ($results | Where-Object { $_.Status -eq "OK" }).Count
$failCount = ($results | Where-Object { $_.Status -eq "FAIL" }).Count
$errorCount = ($results | Where-Object { $_.Status -eq "ERROR" }).Count
$totalCount = $results.Count

Write-Host "Total: $totalCount | OK: $okCount | FAIL: $failCount | ERROR: $errorCount" -ForegroundColor White
Write-Host ""

# Show errors
$errors = $results | Where-Object { $_.Status -ne "OK" }
if ($errors.Count -gt 0) {
    Write-Host "ISSUES FOUND:" -ForegroundColor Yellow
    $errors | ForEach-Object {
        Write-Host "  [$($_.Status)] $($_.Test) - $($_.Detail)" -ForegroundColor $(if($_.Status -eq "FAIL"){"Yellow"}else{"Red"})
    }
}

# Output results as JSON for logging
$results | ConvertTo-Json -Depth 3 | Out-File -FilePath "test_results.json" -Encoding UTF8
Write-Host "`nResults saved to test_results.json"
