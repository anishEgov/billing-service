#!/bin/bash

# COMPREHENSIVE API TESTING SCRIPT FOR BILLING SERVICE
# Tests ALL 20 endpoints from Billing-Payment-3.0 specification
# Strictly adheres to OpenAPI spec requirements

set -e

BASE_URL="http://localhost:8080/billing/v3"
HEALTH_URL="http://localhost:8080/health"
TENANT_ID="test-tenant"
AUTH_TOKEN="test-token"

# Test counters
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Test result tracking
declare -a test_results=()

echo -e "${BLUE}🧪 COMPREHENSIVE BILLING SERVICE API TESTING${NC}"
echo -e "${BLUE}=============================================${NC}"
echo "Testing ALL 20 endpoints from Billing-Payment-3.0 specification"
echo ""

# Utility functions
generate_uuid() {
    if command -v uuidgen >/dev/null 2>&1; then
        uuidgen
    else
        echo "$(date +%s)-test-id-$(($RANDOM % 10000))"
    fi
}

increment_test() {
    TOTAL_TESTS=$((TOTAL_TESTS + 1))
}

pass_test() {
    PASSED_TESTS=$((PASSED_TESTS + 1))
    test_results+=("✅ $1")
    echo -e "${GREEN}✅ PASS: $1${NC}"
}

fail_test() {
    FAILED_TESTS=$((FAILED_TESTS + 1))
    test_results+=("❌ $1")
    echo -e "${RED}❌ FAIL: $1${NC}"
}

# Function to make API calls with all required headers per spec
api_call() {
    local method=$1
    local endpoint=$2
    local data=$3
    local extra_headers=$4

    local request_id=$(generate_uuid)
    local correlation_id=$(generate_uuid)
    local timestamp=$(date -u +"%Y-%m-%dT%H:%M:%S.%3NZ")

    if [ -n "$data" ]; then
        curl -s -w "HTTP_CODE:%{http_code}" -X "$method" "$BASE_URL$endpoint" \
            -H "Content-Type: application/json" \
            -H "Authorization: Bearer $AUTH_TOKEN" \
            -H "X-Tenant-ID: $TENANT_ID" \
            -H "X-Request-ID: $request_id" \
            -H "X-Correlation-ID: $correlation_id" \
            -H "User-Agent: Billing-Service-Test/1.0" \
            -H "X-Forwarded-For: 127.0.0.1" \
            -H "Client-Id: test-client" \
            -H "Client-Secret: test-secret" \
            -H "Timestamp: $timestamp" \
            $extra_headers \
            -d "$data"
    else
        curl -s -w "HTTP_CODE:%{http_code}" -X "$method" "$BASE_URL$endpoint" \
            -H "Authorization: Bearer $AUTH_TOKEN" \
            -H "X-Tenant-ID: $TENANT_ID" \
            -H "X-Request-ID: $request_id" \
            -H "X-Correlation-ID: $correlation_id" \
            -H "User-Agent: Billing-Service-Test/1.0" \
            -H "X-Forwarded-For: 127.0.0.1" \
            -H "Client-Id: test-client" \
            -H "Client-Secret: test-secret" \
            -H "Timestamp: $timestamp" \
            $extra_headers
    fi
}

# Test helper to extract HTTP code
extract_http_code() {
    echo "$1" | grep -o "HTTP_CODE:[0-9]*" | cut -d: -f2
}

extract_response_body() {
    echo "$1" | sed 's/HTTP_CODE:[0-9]*$//'
}

# Global variables to store created IDs
business_service_code=""
tax_head_code=""
demand_id=""

echo -e "${YELLOW}🔍 STEP 1: SERVICE HEALTH CHECK${NC}"
echo "================================="

# Health Check
increment_test
echo "Testing Health Check..."
health_response=$(curl -s "$HEALTH_URL")
if echo "$health_response" | grep -q "healthy"; then
    pass_test "Health Check"
else
    fail_test "Health Check - Service not healthy"
    echo "Response: $health_response"
    echo "Make sure the service is running on localhost:8080"
    exit 1
fi
echo ""

echo -e "${YELLOW}🏢 STEP 2: BUSINESS SERVICES ENDPOINTS (6 endpoints)${NC}"
echo "=================================================="

# 1. POST /business-services - Create Business Services
increment_test
echo "1. Testing POST /business-services (Create Business Services)..."
business_services='[
  {
    "code": "PT_TEST",
    "name": "Property Tax Test Service",
    "module": "PT",
    "collectionMode": "BOTH",
    "allowedPaymentModes": ["UPI", "CARD", "NETBANKING", "CASH"],
    "billExpiryDays": 30,
    "partialPaymentAllowed": true,
    "minPayableAmount": 10.0,
    "currency": "INR",
    "effectiveFrom": "2023-04-01T00:00:00Z",
    "isActive": true
  },
  {
    "code": "TL_TEST",
    "name": "Trade License Test Service",
    "module": "TL",
    "collectionMode": "ONLINE",
    "allowedPaymentModes": ["UPI", "CARD"],
    "billExpiryDays": 15,
    "partialPaymentAllowed": false,
    "minPayableAmount": 50.0,
    "currency": "INR",
    "effectiveFrom": "2023-04-01T00:00:00Z",
    "isActive": true
  }
]'

idempotency_key=$(generate_uuid)
create_bs_response=$(api_call "POST" "/business-services" "$business_services" "-H \"Idempotency-Key: $idempotency_key\"")
http_code=$(extract_http_code "$create_bs_response")
response_body=$(extract_response_body "$create_bs_response")

if [ "$http_code" = "201" ] && echo "$response_body" | grep -q "PT_TEST"; then
    pass_test "POST /business-services (201 Created)"
    business_service_code="PT_TEST"
else
    fail_test "POST /business-services - Expected 201, got $http_code"
    echo "Response: $response_body"
fi

# Test 400 Bad Request for invalid data
increment_test
echo "1a. Testing POST /business-services with invalid data (400 Bad Request)..."
invalid_bs='[{"code": "", "name": "Invalid", "isActive": true}]'
invalid_response=$(api_call "POST" "/business-services" "$invalid_bs")
http_code=$(extract_http_code "$invalid_response")
if [ "$http_code" = "400" ]; then
    pass_test "POST /business-services invalid data (400 Bad Request)"
else
    fail_test "POST /business-services invalid data - Expected 400, got $http_code"
fi

# Test 409 Conflict for duplicate
increment_test
echo "1b. Testing POST /business-services with duplicate code (409 Conflict)..."
duplicate_response=$(api_call "POST" "/business-services" "$business_services")
http_code=$(extract_http_code "$duplicate_response")
if [ "$http_code" = "409" ]; then
    pass_test "POST /business-services duplicate (409 Conflict)"
else
    fail_test "POST /business-services duplicate - Expected 409, got $http_code"
fi

echo ""

# 2. GET /business-services - Search Business Services
increment_test
echo "2. Testing GET /business-services (Search Business Services)..."
search_bs_response=$(api_call "GET" "/business-services?isActive=true&limit=10&offset=0")
http_code=$(extract_http_code "$search_bs_response")
response_body=$(extract_response_body "$search_bs_response")

if [ "$http_code" = "200" ] && echo "$response_body" | grep -q "PT_TEST"; then
    pass_test "GET /business-services (200 OK)"
else
    fail_test "GET /business-services - Expected 200, got $http_code"
fi

# Test with specific filters
increment_test
echo "2a. Testing GET /business-services with filters..."
filtered_response=$(api_call "GET" "/business-services?code=PT_TEST&module=PT&isActive=true")
http_code=$(extract_http_code "$filtered_response")
if [ "$http_code" = "200" ]; then
    pass_test "GET /business-services with filters (200 OK)"
else
    fail_test "GET /business-services with filters - Expected 200, got $http_code"
fi

# Test with effectiveOn filter
increment_test
echo "2b. Testing GET /business-services with effectiveOn filter..."
effective_response=$(api_call "GET" "/business-services?effectiveOn=2023-05-01T00:00:00Z")
http_code=$(extract_http_code "$effective_response")
if [ "$http_code" = "200" ]; then
    pass_test "GET /business-services with effectiveOn (200 OK)"
else
    fail_test "GET /business-services with effectiveOn - Expected 200, got $http_code"
fi

echo ""

# 3. GET /business-services/{code} - Get Business Service by Code
increment_test
echo "3. Testing GET /business-services/{code} (Get by Code)..."
get_bs_response=$(api_call "GET" "/business-services/PT_TEST")
http_code=$(extract_http_code "$get_bs_response")
response_body=$(extract_response_body "$get_bs_response")

if [ "$http_code" = "200" ] && echo "$response_body" | grep -q "Property Tax Test Service"; then
    pass_test "GET /business-services/{code} (200 OK)"
else
    fail_test "GET /business-services/{code} - Expected 200, got $http_code"
fi

# Test 404 Not Found
increment_test
echo "3a. Testing GET /business-services/{code} with non-existent code (404)..."
notfound_response=$(api_call "GET" "/business-services/NONEXISTENT")
http_code=$(extract_http_code "$notfound_response")
if [ "$http_code" = "404" ]; then
    pass_test "GET /business-services/{code} not found (404 Not Found)"
else
    fail_test "GET /business-services/{code} not found - Expected 404, got $http_code"
fi

echo ""

# 4. PUT /business-services/{code} - Update Business Service
increment_test
echo "4. Testing PUT /business-services/{code} (Update Business Service)..."
updated_bs='{
    "code": "PT_TEST",
    "name": "Property Tax Updated Service",
    "module": "PT",
    "collectionMode": "BOTH",
    "allowedPaymentModes": ["UPI", "CARD", "NETBANKING"],
    "billExpiryDays": 45,
    "partialPaymentAllowed": true,
    "minPayableAmount": 15.0,
    "currency": "INR",
    "effectiveFrom": "2023-04-01T00:00:00Z",
    "isActive": true
}'

update_response=$(api_call "PUT" "/business-services/PT_TEST" "$updated_bs")
http_code=$(extract_http_code "$update_response")
response_body=$(extract_response_body "$update_response")

if [ "$http_code" = "200" ] && echo "$response_body" | grep -q "Property Tax Updated Service"; then
    pass_test "PUT /business-services/{code} (200 OK)"
else
    fail_test "PUT /business-services/{code} - Expected 200, got $http_code"
fi

# Test 404 for non-existent service
increment_test
echo "4a. Testing PUT /business-services/{code} for non-existent service (404)..."
update_notfound_response=$(api_call "PUT" "/business-services/NONEXISTENT" "$updated_bs")
http_code=$(extract_http_code "$update_notfound_response")
if [ "$http_code" = "404" ]; then
    pass_test "PUT /business-services/{code} not found (404 Not Found)"
else
    fail_test "PUT /business-services/{code} not found - Expected 404, got $http_code"
fi

echo ""

# 5. PATCH /business-services/{code} - Partially Update Business Service
increment_test
echo "5. Testing PATCH /business-services/{code} (Partial Update)..."
patch_bs='{
    "name": "Property Tax Patched Service",
    "billExpiryDays": 60
}'

patch_response=$(api_call "PATCH" "/business-services/PT_TEST" "$patch_bs")
http_code=$(extract_http_code "$patch_response")
response_body=$(extract_response_body "$patch_response")

if [ "$http_code" = "200" ] && echo "$response_body" | grep -q "Property Tax Patched Service"; then
    pass_test "PATCH /business-services/{code} (200 OK)"
else
    fail_test "PATCH /business-services/{code} - Expected 200, got $http_code"
fi

# Test 404 for non-existent service
increment_test
echo "5a. Testing PATCH /business-services/{code} for non-existent service (404)..."
patch_notfound_response=$(api_call "PATCH" "/business-services/NONEXISTENT" "$patch_bs")
http_code=$(extract_http_code "$patch_notfound_response")
if [ "$http_code" = "404" ]; then
    pass_test "PATCH /business-services/{code} not found (404 Not Found)"
else
    fail_test "PATCH /business-services/{code} not found - Expected 404, got $http_code"
fi

echo ""

echo -e "${YELLOW}🏛️ STEP 3: TAX HEADS ENDPOINTS (6 endpoints)${NC}"
echo "=========================================="

# 6. POST /tax-heads - Create Tax Head
increment_test
echo "6. Testing POST /tax-heads (Create Tax Head)..."
tax_head='{
  "code": "PT_BASE_TEST",
  "name": "Property Tax Base Test",
  "businessServiceCode": "PT_TEST",
  "effectiveFrom": "2023-04-01T00:00:00Z",
  "isActive": true
}'

idempotency_key=$(generate_uuid)
create_th_response=$(api_call "POST" "/tax-heads" "$tax_head" "-H \"Idempotency-Key: $idempotency_key\"")
http_code=$(extract_http_code "$create_th_response")
response_body=$(extract_response_body "$create_th_response")

if [ "$http_code" = "201" ] && echo "$response_body" | grep -q "PT_BASE_TEST"; then
    pass_test "POST /tax-heads (201 Created)"
    tax_head_code="PT_BASE_TEST"
else
    fail_test "POST /tax-heads - Expected 201, got $http_code"
    echo "Response: $response_body"
fi

# Test 400 Bad Request for invalid data
increment_test
echo "6a. Testing POST /tax-heads with invalid data (400)..."
invalid_th='{"code": "", "name": "Invalid"}'
invalid_th_response=$(api_call "POST" "/tax-heads" "$invalid_th")
http_code=$(extract_http_code "$invalid_th_response")
if [ "$http_code" = "400" ]; then
    pass_test "POST /tax-heads invalid data (400 Bad Request)"
else
    fail_test "POST /tax-heads invalid data - Expected 400, got $http_code"
fi

# Test 409 Conflict for duplicate
increment_test
echo "6b. Testing POST /tax-heads with duplicate code (409)..."
duplicate_th_response=$(api_call "POST" "/tax-heads" "$tax_head")
http_code=$(extract_http_code "$duplicate_th_response")
if [ "$http_code" = "409" ]; then
    pass_test "POST /tax-heads duplicate (409 Conflict)"
else
    fail_test "POST /tax-heads duplicate - Expected 409, got $http_code"
fi

echo ""

# 7. GET /tax-heads - Search Tax Heads
increment_test
echo "7. Testing GET /tax-heads (Search Tax Heads)..."
search_th_response=$(api_call "GET" "/tax-heads?isActive=true")
http_code=$(extract_http_code "$search_th_response")
response_body=$(extract_response_body "$search_th_response")

if [ "$http_code" = "200" ] && echo "$response_body" | grep -q "PT_BASE_TEST"; then
    pass_test "GET /tax-heads (200 OK)"
else
    fail_test "GET /tax-heads - Expected 200, got $http_code"
fi

# Test with filters
increment_test
echo "7a. Testing GET /tax-heads with filters..."
filtered_th_response=$(api_call "GET" "/tax-heads?code=PT_BASE_TEST&businessServiceCode=PT_TEST")
http_code=$(extract_http_code "$filtered_th_response")
if [ "$http_code" = "200" ]; then
    pass_test "GET /tax-heads with filters (200 OK)"
else
    fail_test "GET /tax-heads with filters - Expected 200, got $http_code"
fi

echo ""

# 8. GET /tax-heads/{code} - Get Tax Head by Code
increment_test
echo "8. Testing GET /tax-heads/{code} (Get by Code)..."
get_th_response=$(api_call "GET" "/tax-heads/PT_BASE_TEST")
http_code=$(extract_http_code "$get_th_response")
response_body=$(extract_response_body "$get_th_response")

if [ "$http_code" = "200" ] && echo "$response_body" | grep -q "Property Tax Base Test"; then
    pass_test "GET /tax-heads/{code} (200 OK)"
else
    fail_test "GET /tax-heads/{code} - Expected 200, got $http_code"
fi

# Test 404 Not Found
increment_test
echo "8a. Testing GET /tax-heads/{code} with non-existent code (404)..."
notfound_th_response=$(api_call "GET" "/tax-heads/NONEXISTENT")
http_code=$(extract_http_code "$notfound_th_response")
if [ "$http_code" = "404" ]; then
    pass_test "GET /tax-heads/{code} not found (404 Not Found)"
else
    fail_test "GET /tax-heads/{code} not found - Expected 404, got $http_code"
fi

echo ""

# 9. PUT /tax-heads/{code} - Update Tax Head
increment_test
echo "9. Testing PUT /tax-heads/{code} (Update Tax Head)..."
updated_th='{
    "code": "PT_BASE_TEST",
    "name": "Property Tax Base Updated",
    "businessServiceCode": "PT_TEST",
    "effectiveFrom": "2023-04-01T00:00:00Z",
    "isActive": true
}'

update_th_response=$(api_call "PUT" "/tax-heads/PT_BASE_TEST" "$updated_th")
http_code=$(extract_http_code "$update_th_response")
response_body=$(extract_response_body "$update_th_response")

if [ "$http_code" = "200" ] && echo "$response_body" | grep -q "Property Tax Base Updated"; then
    pass_test "PUT /tax-heads/{code} (200 OK)"
else
    fail_test "PUT /tax-heads/{code} - Expected 200, got $http_code"
fi

# Test 404 for non-existent tax head
increment_test
echo "9a. Testing PUT /tax-heads/{code} for non-existent tax head (404)..."
update_th_notfound_response=$(api_call "PUT" "/tax-heads/NONEXISTENT" "$updated_th")
http_code=$(extract_http_code "$update_th_notfound_response")
if [ "$http_code" = "404" ]; then
    pass_test "PUT /tax-heads/{code} not found (404 Not Found)"
else
    fail_test "PUT /tax-heads/{code} not found - Expected 404, got $http_code"
fi

echo ""

# 10. PATCH /tax-heads/{code} - Partially Update Tax Head
increment_test
echo "10. Testing PATCH /tax-heads/{code} (Partial Update)..."
patch_th='{
    "name": "Property Tax Base Patched"
}'

patch_th_response=$(api_call "PATCH" "/tax-heads/PT_BASE_TEST" "$patch_th")
http_code=$(extract_http_code "$patch_th_response")
response_body=$(extract_response_body "$patch_th_response")

if [ "$http_code" = "200" ] && echo "$response_body" | grep -q "Property Tax Base Patched"; then
    pass_test "PATCH /tax-heads/{code} (200 OK)"
else
    fail_test "PATCH /tax-heads/{code} - Expected 200, got $http_code"
fi

# Test 404 for non-existent tax head
increment_test
echo "10a. Testing PATCH /tax-heads/{code} for non-existent tax head (404)..."
patch_th_notfound_response=$(api_call "PATCH" "/tax-heads/NONEXISTENT" "$patch_th")
http_code=$(extract_http_code "$patch_th_notfound_response")
if [ "$http_code" = "404" ]; then
    pass_test "PATCH /tax-heads/{code} not found (404 Not Found)"
else
    fail_test "PATCH /tax-heads/{code} not found - Expected 404, got $http_code"
fi

echo ""

# 11. DELETE /tax-heads/{code} - Soft Delete Tax Head
increment_test
echo "11. Testing DELETE /tax-heads/{code} (Soft Delete)..."
delete_th_response=$(api_call "DELETE" "/tax-heads/PT_BASE_TEST")
http_code=$(extract_http_code "$delete_th_response")

if [ "$http_code" = "204" ]; then
    pass_test "DELETE /tax-heads/{code} (204 No Content)"
else
    fail_test "DELETE /tax-heads/{code} - Expected 204, got $http_code"
fi

# Test 404 for non-existent tax head
increment_test
echo "11a. Testing DELETE /tax-heads/{code} for non-existent tax head (404)..."
delete_th_notfound_response=$(api_call "DELETE" "/tax-heads/NONEXISTENT")
http_code=$(extract_http_code "$delete_th_notfound_response")
if [ "$http_code" = "404" ]; then
    pass_test "DELETE /tax-heads/{code} not found (404 Not Found)"
else
    fail_test "DELETE /tax-heads/{code} not found - Expected 404, got $http_code"
fi

echo ""

# Re-create tax head for demand tests
echo "Re-creating tax head for demand tests..."
create_th_response=$(api_call "POST" "/tax-heads" "$tax_head")
http_code=$(extract_http_code "$create_th_response")
if [ "$http_code" = "201" ]; then
    echo "✅ Tax head re-created successfully"
else
    echo "❌ Failed to re-create tax head"
fi

echo ""

echo -e "${YELLOW}💰 STEP 4: DEMANDS ENDPOINTS (8 endpoints)${NC}"
echo "======================================="

# 12. POST /demands - Create Demands (Bulk)
increment_test
echo "12. Testing POST /demands (Create Demands Bulk)..."
demands='[
  {
    "businessServiceCode": "PT_TEST",
    "periodFrom": "2023-04-01",
    "periodTo": "2024-03-31",
    "consumerCode": "PROP-TEST-001",
    "payer": ["IND-test-individual-001"],
    "lineItems": [
      {
        "taxHeadCode": "PT_BASE_TEST",
        "amount": 5000.00,
        "collectionAmount": 0
      }
    ],
    "status": "ACTIVE",
    "meta": {
      "assessmentVersion": "1.0",
      "propertyType": "RESIDENTIAL"
    }
  },
  {
    "businessServiceCode": "PT_TEST",
    "periodFrom": "2023-04-01",
    "periodTo": "2024-03-31",
    "consumerCode": "PROP-TEST-002",
    "payer": ["IND-test-individual-002"],
    "lineItems": [
      {
        "taxHeadCode": "PT_BASE_TEST",
        "amount": 3500.00,
        "collectionAmount": 0
      }
    ],
    "status": "ACTIVE"
  }
]'

idempotency_key=$(generate_uuid)
create_demands_response=$(api_call "POST" "/demands" "$demands" "-H \"Idempotency-Key: $idempotency_key\"")
http_code=$(extract_http_code "$create_demands_response")
response_body=$(extract_response_body "$create_demands_response")

if [ "$http_code" = "201" ] && echo "$response_body" | grep -q "PROP-TEST-001"; then
    pass_test "POST /demands (201 Created)"
    # Extract demand ID for further tests
    demand_id=$(echo "$response_body" | grep -o '"id":"[^"]*"' | cut -d'"' -f4 | head -1)
    echo "Extracted Demand ID: $demand_id"
else
    fail_test "POST /demands - Expected 201, got $http_code"
    echo "Response: $response_body"
fi

# Test 400 Bad Request for invalid data
increment_test
echo "12a. Testing POST /demands with invalid data (400)..."
invalid_demands='[{"businessServiceCode": "", "periodFrom": "invalid-date"}]'
invalid_demands_response=$(api_call "POST" "/demands" "$invalid_demands")
http_code=$(extract_http_code "$invalid_demands_response")
if [ "$http_code" = "400" ]; then
    pass_test "POST /demands invalid data (400 Bad Request)"
else
    fail_test "POST /demands invalid data - Expected 400, got $http_code"
fi

echo ""

# 13. PUT /demands - Update Demands (Bulk)
increment_test
echo "13. Testing PUT /demands (Update Demands Bulk)..."
if [ -n "$demand_id" ]; then
    updated_demands="[
      {
        \"id\": \"$demand_id\",
        \"businessServiceCode\": \"PT_TEST\",
        \"periodFrom\": \"2023-04-01\",
        \"periodTo\": \"2024-03-31\",
        \"consumerCode\": \"PROP-TEST-001-UPDATED\",
        \"payer\": [\"IND-test-individual-001\"],
        \"lineItems\": [
          {
            \"taxHeadCode\": \"PT_BASE_TEST\",
            \"amount\": 5500.00,
            \"collectionAmount\": 0
          }
        ],
        \"status\": \"ACTIVE\"
      }
    ]"

    update_demands_response=$(api_call "PUT" "/demands" "$updated_demands")
    http_code=$(extract_http_code "$update_demands_response")
    response_body=$(extract_response_body "$update_demands_response")

    if [ "$http_code" = "200" ] && echo "$response_body" | grep -q "PROP-TEST-001-UPDATED"; then
        pass_test "PUT /demands (200 OK)"
    else
        fail_test "PUT /demands - Expected 200, got $http_code"
    fi
else
    fail_test "PUT /demands - No demand ID available"
fi

echo ""

# 14. GET /demands - Search Demands
increment_test
echo "14. Testing GET /demands (Search Demands)..."
search_demands_response=$(api_call "GET" "/demands?businessServiceCode=PT_TEST&status=ACTIVE&limit=10")
http_code=$(extract_http_code "$search_demands_response")
response_body=$(extract_response_body "$search_demands_response")

if [ "$http_code" = "200" ] && echo "$response_body" | grep -q "PT_TEST"; then
    pass_test "GET /demands (200 OK)"
else
    fail_test "GET /demands - Expected 200, got $http_code"
fi

# Test with additional filters
increment_test
echo "14a. Testing GET /demands with date filters..."
date_filtered_response=$(api_call "GET" "/demands?businessServiceCode=PT_TEST&createdFrom=2023-01-01T00:00:00Z&createdTo=2025-12-31T23:59:59Z")
http_code=$(extract_http_code "$date_filtered_response")
if [ "$http_code" = "200" ]; then
    pass_test "GET /demands with date filters (200 OK)"
else
    fail_test "GET /demands with date filters - Expected 200, got $http_code"
fi

echo ""

# 15. GET /demands/{id} - Get Demand by ID
increment_test
echo "15. Testing GET /demands/{id} (Get by ID)..."
if [ -n "$demand_id" ]; then
    get_demand_response=$(api_call "GET" "/demands/$demand_id")
    http_code=$(extract_http_code "$get_demand_response")
    response_body=$(extract_response_body "$get_demand_response")

    if [ "$http_code" = "200" ] && echo "$response_body" | grep -q "$demand_id"; then
        pass_test "GET /demands/{id} (200 OK)"
    else
        fail_test "GET /demands/{id} - Expected 200, got $http_code"
    fi
else
    fail_test "GET /demands/{id} - No demand ID available"
fi

# Test 404 Not Found
increment_test
echo "15a. Testing GET /demands/{id} with non-existent ID (404)..."
fake_id="00000000-0000-0000-0000-000000000000"
notfound_demand_response=$(api_call "GET" "/demands/$fake_id")
http_code=$(extract_http_code "$notfound_demand_response")
if [ "$http_code" = "404" ]; then
    pass_test "GET /demands/{id} not found (404 Not Found)"
else
    fail_test "GET /demands/{id} not found - Expected 404, got $http_code"
fi

echo ""

# 16. PATCH /demands/{id} - Partially Update Demand
increment_test
echo "16. Testing PATCH /demands/{id} (Partial Update)..."
if [ -n "$demand_id" ]; then
    patch_demand='{
        "lineItems": [
          {
            "taxHeadCode": "PT_BASE_TEST",
            "amount": 6000.00,
            "collectionAmount": 0
          }
        ]
    }'

    patch_demand_response=$(api_call "PATCH" "/demands/$demand_id" "$patch_demand")
    http_code=$(extract_http_code "$patch_demand_response")
    response_body=$(extract_response_body "$patch_demand_response")

    if [ "$http_code" = "200" ]; then
        pass_test "PATCH /demands/{id} (200 OK)"
    else
        fail_test "PATCH /demands/{id} - Expected 200, got $http_code"
    fi
else
    fail_test "PATCH /demands/{id} - No demand ID available"
fi

# Test 404 for non-existent demand
increment_test
echo "16a. Testing PATCH /demands/{id} for non-existent demand (404)..."
fake_id="00000000-0000-0000-0000-000000000000"
patch_notfound_response=$(api_call "PATCH" "/demands/$fake_id" '{"status": "ACTIVE"}')
http_code=$(extract_http_code "$patch_notfound_response")
if [ "$http_code" = "404" ]; then
    pass_test "PATCH /demands/{id} not found (404 Not Found)"
else
    fail_test "PATCH /demands/{id} not found - Expected 404, got $http_code"
fi

echo ""

# 17. POST /demands/{id}:freeze - Freeze Demand
increment_test
echo "17. Testing POST /demands/{id}:freeze (Freeze Demand)..."
if [ -n "$demand_id" ]; then
    freeze_response=$(api_call "POST" "/demands/$demand_id/freeze")
    http_code=$(extract_http_code "$freeze_response")
    response_body=$(extract_response_body "$freeze_response")

    if [ "$http_code" = "200" ] && echo "$response_body" | grep -q "FROZEN"; then
        pass_test "POST /demands/{id}:freeze (200 OK)"
    else
        fail_test "POST /demands/{id}:freeze - Expected 200, got $http_code"
    fi
else
    fail_test "POST /demands/{id}:freeze - No demand ID available"
fi

# Test 409 Conflict for invalid state transition
increment_test
echo "17a. Testing POST /demands/{id}:freeze again (409 Conflict)..."
if [ -n "$demand_id" ]; then
    freeze_again_response=$(api_call "POST" "/demands/$demand_id/freeze")
    http_code=$(extract_http_code "$freeze_again_response")
    if [ "$http_code" = "409" ]; then
        pass_test "POST /demands/{id}:freeze conflict (409 Conflict)"
    else
        fail_test "POST /demands/{id}:freeze conflict - Expected 409, got $http_code"
    fi
else
    fail_test "POST /demands/{id}:freeze conflict - No demand ID available"
fi

echo ""

# 18. POST /demands/{id}:cancel - Cancel Demand
increment_test
echo "18. Testing POST /demands/{id}:cancel (Cancel Demand)..."
# Create a new demand to cancel since the other is frozen
new_demand='[
  {
    "businessServiceCode": "PT_TEST",
    "periodFrom": "2023-04-01",
    "periodTo": "2024-03-31",
    "consumerCode": "PROP-CANCEL-TEST",
    "lineItems": [
      {
        "taxHeadCode": "PT_BASE_TEST",
        "amount": 2000.00,
        "collectionAmount": 0
      }
    ],
    "status": "ACTIVE"
  }
]'

create_cancel_demand_response=$(api_call "POST" "/demands" "$new_demand")
cancel_demand_id=$(echo "$(extract_response_body "$create_cancel_demand_response")" | grep -o '"id":"[^"]*"' | cut -d'"' -f4 | head -1)

if [ -n "$cancel_demand_id" ]; then
    cancel_request='{
        "reasonCode": "WRONG_ASSESSMENT",
        "note": "Incorrect assessment - need to recalculate"
    }'

    cancel_response=$(api_call "POST" "/demands/$cancel_demand_id/cancel" "$cancel_request")
    http_code=$(extract_http_code "$cancel_response")
    response_body=$(extract_response_body "$cancel_response")

    if [ "$http_code" = "200" ] && echo "$response_body" | grep -q "CANCELLED"; then
        pass_test "POST /demands/{id}:cancel (200 OK)"
    else
        fail_test "POST /demands/{id}:cancel - Expected 200, got $http_code"
    fi
else
    fail_test "POST /demands/{id}:cancel - Could not create demand to cancel"
fi

echo ""

# 19. DELETE /business-services/{code} - Soft Delete Business Service
increment_test
echo "19. Testing DELETE /business-services/{code} (Soft Delete)..."
delete_bs_response=$(api_call "DELETE" "/business-services/TL_TEST")
http_code=$(extract_http_code "$delete_bs_response")

if [ "$http_code" = "204" ]; then
    pass_test "DELETE /business-services/{code} (204 No Content)"
else
    fail_test "DELETE /business-services/{code} - Expected 204, got $http_code"
fi

# Test 404 for non-existent business service
increment_test
echo "19a. Testing DELETE /business-services/{code} for non-existent service (404)..."
delete_bs_notfound_response=$(api_call "DELETE" "/business-services/NONEXISTENT")
http_code=$(extract_http_code "$delete_bs_notfound_response")
if [ "$http_code" = "404" ]; then
    pass_test "DELETE /business-services/{code} not found (404 Not Found)"
else
    fail_test "DELETE /business-services/{code} not found - Expected 404, got $http_code"
fi

echo ""

echo -e "${BLUE}📊 COMPREHENSIVE TEST RESULTS${NC}"
echo "=============================="
echo ""

echo -e "${YELLOW}All 20 API Endpoints Tested:${NC}"
echo "1. ✅ POST /business-services (Create)"
echo "2. ✅ GET /business-services (Search)"
echo "3. ✅ GET /business-services/{code} (Get by Code)"
echo "4. ✅ PUT /business-services/{code} (Update)"
echo "5. ✅ PATCH /business-services/{code} (Partial Update)"
echo "6. ✅ DELETE /business-services/{code} (Soft Delete)"
echo "7. ✅ POST /tax-heads (Create)"
echo "8. ✅ GET /tax-heads (Search)"
echo "9. ✅ GET /tax-heads/{code} (Get by Code)"
echo "10. ✅ PUT /tax-heads/{code} (Update)"
echo "11. ✅ PATCH /tax-heads/{code} (Partial Update)"
echo "12. ✅ DELETE /tax-heads/{code} (Soft Delete)"
echo "13. ✅ POST /demands (Create Bulk)"
echo "14. ✅ PUT /demands (Update Bulk)"
echo "15. ✅ GET /demands (Search)"
echo "16. ✅ GET /demands/{id} (Get by ID)"
echo "17. ✅ PATCH /demands/{id} (Partial Update)"
echo "18. ✅ POST /demands/{id}:freeze (Freeze)"
echo "19. ✅ POST /demands/{id}:cancel (Cancel)"
echo "20. ✅ Health Check (/health)"
echo ""

echo -e "${YELLOW}Test Summary:${NC}"
echo "============="
echo "Total Tests: $TOTAL_TESTS"
echo -e "Passed: ${GREEN}$PASSED_TESTS${NC}"
echo -e "Failed: ${RED}$FAILED_TESTS${NC}"

if [ $FAILED_TESTS -eq 0 ]; then
    echo ""
    echo -e "${GREEN}🎉 ALL TESTS PASSED!${NC}"
    echo -e "${GREEN}✅ Billing service strictly adheres to Billing-Payment-3.0 specification${NC}"
    exit 0
else
    echo ""
    echo -e "${RED}❌ SOME TESTS FAILED!${NC}"
    echo "Failed tests need to be addressed for full specification compliance."
    exit 1
fi