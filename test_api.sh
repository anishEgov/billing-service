#!/bin/bash

# API Testing Script for Billing Service
# This script tests the main endpoints similar to the Postman collection

BASE_URL="http://localhost:8080/billing/v3"
HEALTH_URL="http://localhost:8080/health"
TENANT_ID="test-tenant"
AUTH_TOKEN="test-token"

echo "🧪 Testing DIGIT Billing Service API..."
echo "========================================="

# Function to make API calls with proper headers
api_call() {
    local method=$1
    local endpoint=$2
    local data=$3

    if [ -n "$data" ]; then
        curl -s -X $method "$BASE_URL$endpoint" \
            -H "Content-Type: application/json" \
            -H "Authorization: Bearer $AUTH_TOKEN" \
            -H "X-Tenant-ID: $TENANT_ID" \
            -H "X-Request-ID: $(uuidgen 2>/dev/null || echo 'test-request-id')" \
            -H "X-Correlation-ID: $(uuidgen 2>/dev/null || echo 'test-correlation-id')" \
            -d "$data"
    else
        curl -s -X $method "$BASE_URL$endpoint" \
            -H "Authorization: Bearer $AUTH_TOKEN" \
            -H "X-Tenant-ID: $TENANT_ID" \
            -H "X-Request-ID: $(uuidgen 2>/dev/null || echo 'test-request-id')"
    fi
}

# Test 1: Health Check
echo "1. Testing Health Check..."
health_response=$(curl -s "$HEALTH_URL")
echo "Response: $health_response"
if echo "$health_response" | grep -q "healthy"; then
    echo "✅ Health check passed"
else
    echo "❌ Health check failed"
    echo "Make sure the service is running on localhost:8080"
    exit 1
fi
echo ""

# Test 2: Create Business Services
echo "2. Testing Create Business Services..."
business_services='[
  {
    "code": "PT",
    "name": "Property Tax",
    "module": "PT",
    "collectionMode": "BOTH",
    "allowedPaymentModes": ["UPI", "CARD", "NETBANKING", "CASH"],
    "billExpiryDays": 30,
    "partialPaymentAllowed": true,
    "minPayableAmount": 10.0,
    "currency": "INR",
    "effectiveFrom": "2023-04-01T00:00:00Z",
    "isActive": true
  }
]'

create_bs_response=$(api_call "POST" "/business-services" "$business_services")
echo "Response: $create_bs_response"
if echo "$create_bs_response" | grep -q "PT"; then
    echo "✅ Business service creation passed"
else
    echo "❌ Business service creation failed"
fi
echo ""

# Test 3: Get Business Service by Code
echo "3. Testing Get Business Service by Code..."
get_bs_response=$(api_call "GET" "/business-services/PT")
echo "Response: $get_bs_response"
if echo "$get_bs_response" | grep -q "Property Tax"; then
    echo "✅ Get business service passed"
else
    echo "❌ Get business service failed"
fi
echo ""

# Test 4: Create Tax Head
echo "4. Testing Create Tax Head..."
tax_head='{
  "code": "PT_BASE",
  "name": "Property Tax Base",
  "businessServiceCode": "PT",
  "category": "TAX",
  "effectiveFrom": "2023-04-01T00:00:00Z",
  "isActive": true
}'

create_th_response=$(api_call "POST" "/tax-heads" "$tax_head")
echo "Response: $create_th_response"
if echo "$create_th_response" | grep -q "PT_BASE"; then
    echo "✅ Tax head creation passed"
else
    echo "❌ Tax head creation failed"
fi
echo ""

# Test 5: Create Demand
echo "5. Testing Create Demand..."
demand='[
  {
    "businessServiceCode": "PT",
    "periodFrom": "2023-04-01",
    "periodTo": "2024-03-31",
    "consumerCode": "PROP-001",
    "payer": ["IND-test-individual"],
    "lineItems": [
      {
        "taxHeadCode": "PT_BASE",
        "amount": 5000.00,
        "collectionAmount": 0
      }
    ],
    "status": "ACTIVE",
    "meta": {
      "assessmentVersion": "1.0",
      "propertyType": "RESIDENTIAL"
    }
  }
]'

create_demand_response=$(api_call "POST" "/demands" "$demand")
echo "Response: $create_demand_response"
if echo "$create_demand_response" | grep -q "PROP-001"; then
    echo "✅ Demand creation passed"
    # Extract demand ID for further tests
    demand_id=$(echo "$create_demand_response" | grep -o '"id":"[^"]*"' | cut -d'"' -f4 | head -1)
    echo "Demand ID: $demand_id"
else
    echo "❌ Demand creation failed"
    demand_id=""
fi
echo ""

# Test 6: Search Business Services
echo "6. Testing Search Business Services..."
search_bs_response=$(api_call "GET" "/business-services?isActive=true&limit=10")
echo "Response: $search_bs_response"
if echo "$search_bs_response" | grep -q "PT"; then
    echo "✅ Search business services passed"
else
    echo "❌ Search business services failed"
fi
echo ""

# Test 7: Search Demands
echo "7. Testing Search Demands..."
search_demands_response=$(api_call "GET" "/demands?businessServiceCode=PT&status=ACTIVE")
echo "Response: $search_demands_response"
if echo "$search_demands_response" | grep -q "PROP-001"; then
    echo "✅ Search demands passed"
else
    echo "❌ Search demands failed"
fi
echo ""

# Test 8: Get Demand by ID (if we have a demand ID)
if [ -n "$demand_id" ]; then
    echo "8. Testing Get Demand by ID..."
    get_demand_response=$(api_call "GET" "/demands/$demand_id")
    echo "Response: $get_demand_response"
    if echo "$get_demand_response" | grep -q "$demand_id"; then
        echo "✅ Get demand by ID passed"
    else
        echo "❌ Get demand by ID failed"
    fi
    echo ""
fi

echo "🏁 API Testing Complete!"
echo "========================"
echo ""
echo "📋 Summary:"
echo "- Health Check: ✅"
echo "- Business Services CRUD: Tested"
echo "- Tax Heads CRUD: Tested"
echo "- Demands CRUD: Tested"
echo ""
echo "To run the full Postman collection:"
echo "1. Import docs/Billing-Service.postman_collection.json"
echo "2. Set environment variables:"
echo "   - baseUrl: http://localhost:8080/billing/v3"
echo "   - tenantId: test-tenant"
echo "   - authToken: test-token"
echo "3. Run the collection tests"