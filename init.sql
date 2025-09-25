-- Initialize database with required extensions and test data

-- Create UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create test database for running tests
CREATE DATABASE billing_test_db;

-- Grant permissions
GRANT ALL PRIVILEGES ON DATABASE billing_db TO billing_user;
GRANT ALL PRIVILEGES ON DATABASE billing_test_db TO billing_user;

-- Connect to test database and create extensions
\c billing_test_db;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Switch back to main database
\c billing_db;

-- Insert sample data for testing
INSERT INTO business_services (
    id, code, name, module, collection_mode, allowed_payment_modes,
    bill_expiry_days, partial_payment_allowed, min_payable_amount,
    currency, effective_from, is_active, tenant_id, created_by, created_time
) VALUES (
    uuid_generate_v4(),
    'PT_SAMPLE',
    'Property Tax Sample',
    'PT',
    'BOTH',
    ARRAY['UPI', 'CARD', 'NETBANKING', 'CASH'],
    30,
    true,
    10.0,
    'INR',
    '2023-04-01T00:00:00Z',
    true,
    'sample-tenant',
    'system',
    NOW()
) ON CONFLICT (code) DO NOTHING;

INSERT INTO tax_heads (
    id, code, name, business_service_code, category,
    effective_from, is_active, tenant_id, created_by, created_time
) VALUES (
    uuid_generate_v4(),
    'PT_BASE_SAMPLE',
    'Property Tax Base Sample',
    'PT_SAMPLE',
    'TAX',
    '2023-04-01T00:00:00Z',
    true,
    'sample-tenant',
    'system',
    NOW()
) ON CONFLICT (code) DO NOTHING;

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_business_services_effective_date
ON business_services(effective_from, effective_to)
WHERE is_active = true;

CREATE INDEX IF NOT EXISTS idx_tax_heads_effective_date
ON tax_heads(effective_from, effective_to)
WHERE is_active = true;

CREATE INDEX IF NOT EXISTS idx_demands_composite
ON demands(tenant_id, business_service_code, consumer_code, status);

CREATE INDEX IF NOT EXISTS idx_line_items_composite
ON line_items(tenant_id, tax_head_code, demand_id);

-- Add partial index for active demands
CREATE INDEX IF NOT EXISTS idx_demands_active
ON demands(tenant_id, created_time DESC)
WHERE status IN ('ACTIVE', 'DRAFT');

-- Add GIN index for JSONB columns for better performance
CREATE INDEX IF NOT EXISTS idx_demands_meta_gin ON demands USING GIN (meta);
CREATE INDEX IF NOT EXISTS idx_line_items_metadata_gin ON line_items USING GIN (metadata);