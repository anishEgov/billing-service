CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE business_services (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(32) UNIQUE NOT NULL,
    name VARCHAR(128) NOT NULL,
    module VARCHAR(64) NOT NULL,
    collection_mode VARCHAR(20) DEFAULT 'BOTH' CHECK (collection_mode IN ('ONLINE', 'OFFLINE', 'BOTH')),
    allowed_payment_modes TEXT[],
    bill_expiry_days INTEGER DEFAULT 30,
    partial_payment_allowed BOOLEAN DEFAULT FALSE,
    min_payable_amount DECIMAL(15,2) DEFAULT 0,
    currency CHAR(3) DEFAULT 'INR',
    rounding_rule_code VARCHAR(64),
    effective_from TIMESTAMP WITH TIME ZONE NOT NULL,
    effective_to TIMESTAMP WITH TIME ZONE,
    is_active BOOLEAN DEFAULT TRUE,
    version INTEGER DEFAULT 1,
    tenant_id VARCHAR(64) NOT NULL,
    created_by VARCHAR(64) NOT NULL,
    created_time TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    last_modified_by VARCHAR(64),
    last_modified_time TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_business_services_code ON business_services(code);
CREATE INDEX idx_business_services_module ON business_services(module);
CREATE INDEX idx_business_services_tenant ON business_services(tenant_id);
CREATE INDEX idx_business_services_active ON business_services(is_active);