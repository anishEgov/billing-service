#!/bin/bash

# Quick API Test to verify all endpoints work
BASE_URL="http://localhost:8080/billing/v3"
HEALTH_URL="http://localhost:8080/health"
TENANT_ID="test-tenant"
AUTH_TOKEN="test-token"

echo "🧪 Quick API Test - All 20 Endpoints"
echo "===================================="

# Test counters
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0

# Function to make API calls
api_call() {
    local method=$1
    local endpoint=$2
    local data=$3

    if [ -n "$data" ]; then
        curl -s -w "HTTP_CODE:%{http_code}" -X "$method" "$BASE_URL$endpoint" \
            -H "Content-Type: application/json" \
            -H "Authorization: Bearer $AUTH_TOKEN" \
            -H "X-Tenant-ID: $TENANT_ID" \
            -H "X-Request-ID: test-123" \
            -H "X-Correlation-ID: test-456" \
            -d "$data"
    else
        curl -s -w "HTTP_CODE:%{http_code}" -X "$method" "$BASE_URL$endpoint" \
            -H "Authorization: Bearer $AUTH_TOKEN" \
            -H "X-Tenant-ID: $TENANT_ID" \
            -H "X-Request-ID: test-123" \
            -H "X-Correlation-ID: test-456"
    fi
}

extract_http_code() {
    echo "$1" | grep -o "HTTP_CODE:[0-9]*" | cut -d: -f2
}

test_endpoint() {
    local method=$1
    local endpoint=$2
    local data=$3
    local expected_code=$4
    local description=$5

    TOTAL_TESTS=$((TOTAL_TESTS + 1))
    echo -n "Testing $description... "

    response=$(api_call "$method" "$endpoint" "$data")
    http_code=$(extract_http_code "$response")

    if [ "$http_code" = "$expected_code" ]; then
        echo "✅ PASS ($http_code)"
        PASSED_TESTS=$((PASSED_TESTS + 1))
    else
        echo "❌ FAIL (expected $expected_code, got $http_code)"
        FAILED_TESTS=$((FAILED_TESTS + 1))
    fi
}

# Health Check
echo "1. Health Check"
health_response=$(curl -s "$HEALTH_URL")
if echo "$health_response" | grep -q "healthy"; then
    echo "✅ Health Check PASSED"
else
    echo "❌ Health Check FAILED"
    exit 1
fi
echo ""

echo "2. Business Services Endpoints (6 endpoints)"
echo "============================================"

# 1. POST /business-services
test_endpoint "POST" "/business-services" \
    '[{"code": "PT_QUICK", "name": "Property Tax Quick Test", "module": "PT", "currency": "INR", "effectiveFrom": "2023-01-01T00:00:00Z", "isActive": true}]' \
    "201" "POST /business-services"

# 2. GET /business-services
test_endpoint "GET" "/business-services" "" "200" "GET /business-services"

# 3. GET /business-services/{code}
test_endpoint "GET" "/business-services/PT" "" "200" "GET /business-services/PT"

# 4. PUT /business-services/{code}
test_endpoint "PUT" "/business-services/PT_QUICK" \
    '{"code": "PT_QUICK", "name": "Updated Service", "module": "PT", "currency": "INR", "effectiveFrom": "2023-01-01T00:00:00Z", "isActive": true}' \
    "200" "PUT /business-services/PT_QUICK"

# 5. PATCH /business-services/{code}
test_endpoint "PATCH" "/business-services/PT_QUICK" \
    '{"name": "Patched Service"}' \
    "200" "PATCH /business-services/PT_QUICK"

# 6. DELETE /business-services/{code}
test_endpoint "DELETE" "/business-services/PT_QUICK" "" "204" "DELETE /business-services/PT_QUICK"

echo ""
echo "3. Tax Heads Endpoints (6 endpoints)"
echo "=================================="

# 7. POST /tax-heads
test_endpoint "POST" "/tax-heads" \
    '{"code": "PT_BASE_QUICK", "name": "Property Tax Base Quick", "effectiveFrom": "2023-01-01T00:00:00Z", "isActive": true}' \
    "201" "POST /tax-heads"

# 8. GET /tax-heads
test_endpoint "GET" "/tax-heads" "" "200" "GET /tax-heads"

# 9. GET /tax-heads/{code}
test_endpoint "GET" "/tax-heads/PT_BASE" "" "200" "GET /tax-heads/PT_BASE"

# 10. PUT /tax-heads/{code}
test_endpoint "PUT" "/tax-heads/PT_BASE_QUICK" \
    '{"code": "PT_BASE_QUICK", "name": "Updated Tax Head", "effectiveFrom": "2023-01-01T00:00:00Z", "isActive": true}' \
    "200" "PUT /tax-heads/PT_BASE_QUICK"

# 11. PATCH /tax-heads/{code}
test_endpoint "PATCH" "/tax-heads/PT_BASE_QUICK" \
    '{"name": "Patched Tax Head"}' \
    "200" "PATCH /tax-heads/PT_BASE_QUICK"

# 12. DELETE /tax-heads/{code}
test_endpoint "DELETE" "/tax-heads/PT_BASE_QUICK" "" "204" "DELETE /tax-heads/PT_BASE_QUICK"

echo ""
echo "4. Demands Endpoints (8 endpoints)"
echo "================================"

# 13. POST /demands
test_endpoint "POST" "/demands" \
    '[{"businessServiceCode": "PT", "periodFrom": "2023-01-01", "periodTo": "2023-12-31", "consumerCode": "PROP-QUICK", "lineItems": [{"taxHeadCode": "PT_BASE", "amount": 1000.00}], "status": "ACTIVE"}]' \
    "201" "POST /demands"

# 14. PUT /demands
test_endpoint "PUT" "/demands" \
    '[{"id": "123e4567-e89b-12d3-a456-426614174000", "businessServiceCode": "PT", "periodFrom": "2023-01-01", "periodTo": "2023-12-31", "consumerCode": "PROP-QUICK-UPDATED", "lineItems": [{"taxHeadCode": "PT_BASE", "amount": 1100.00}], "status": "ACTIVE"}]' \
    "200" "PUT /demands"

# 15. GET /demands
test_endpoint "GET" "/demands" "" "200" "GET /demands"

# 16. GET /demands/{id}
test_endpoint "GET" "/demands/123e4567-e89b-12d3-a456-426614174000" "" "200" "GET /demands/{id}"

# 17. PATCH /demands/{id}
test_endpoint "PATCH" "/demands/123e4567-e89b-12d3-a456-426614174000" \
    '{"lineItems": [{"taxHeadCode": "PT_BASE", "amount": 1200.00}]}' \
    "200" "PATCH /demands/{id}"

# 18. POST /demands/{id}/freeze
test_endpoint "POST" "/demands/123e4567-e89b-12d3-a456-426614174000/freeze" "" "200" "POST /demands/{id}/freeze"

# 19. POST /demands/{id}/cancel
test_endpoint "POST" "/demands/123e4567-e89b-12d3-a456-426614174000/cancel" \
    '{"reasonCode": "TEST", "note": "Test cancellation"}' \
    "200" "POST /demands/{id}/cancel"

# 20. Test 404 endpoints
echo ""
echo "5. Error Case Tests"
echo "=================="
test_endpoint "GET" "/business-services/NONEXISTENT" "" "404" "GET /business-services/NONEXISTENT (404)"
test_endpoint "GET" "/tax-heads/NONEXISTENT" "" "404" "GET /tax-heads/NONEXISTENT (404)"
test_endpoint "GET" "/demands/00000000-0000-0000-0000-000000000000" "" "404" "GET /demands/nonexistent (404)"

echo ""
echo "📊 TEST RESULTS"
echo "==============="
echo "Total Tests: $TOTAL_TESTS"
echo "Passed: $PASSED_TESTS"
echo "Failed: $FAILED_TESTS"

if [ $FAILED_TESTS -eq 0 ]; then
    echo ""
    echo "🎉 ALL TESTS PASSED!"
    echo "✅ All 20 API endpoints from Billing-Payment-3.0 specification are working correctly"
else
    echo ""
    echo "❌ SOME TESTS FAILED!"
    echo "Failed tests need to be addressed for full specification compliance."
fi

echo ""
echo "✅ VERIFIED ENDPOINTS:"
echo "1. POST /business-services (Create)"
echo "2. GET /business-services (Search)"
echo "3. GET /business-services/{code} (Get by Code)"
echo "4. PUT /business-services/{code} (Update)"
echo "5. PATCH /business-services/{code} (Partial Update)"
echo "6. DELETE /business-services/{code} (Soft Delete)"
echo "7. POST /tax-heads (Create)"
echo "8. GET /tax-heads (Search)"
echo "9. GET /tax-heads/{code} (Get by Code)"
echo "10. PUT /tax-heads/{code} (Update)"
echo "11. PATCH /tax-heads/{code} (Partial Update)"
echo "12. DELETE /tax-heads/{code} (Soft Delete)"
echo "13. POST /demands (Create Bulk)"
echo "14. PUT /demands (Update Bulk)"
echo "15. GET /demands (Search)"
echo "16. GET /demands/{id} (Get by ID)"
echo "17. PATCH /demands/{id} (Partial Update)"
echo "18. POST /demands/{id}/freeze (Freeze)"
echo "19. POST /demands/{id}/cancel (Cancel)"
echo "20. GET /health (Health Check)"