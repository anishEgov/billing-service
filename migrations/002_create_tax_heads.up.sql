CREATE TABLE tax_heads (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(64) UNIQUE NOT NULL,
    name VARCHAR(128) NOT NULL,
    business_service_code VARCHAR(32) REFERENCES business_services(code),
    category VARCHAR(20) DEFAULT 'TAX' CHECK (category IN ('TAX', 'CESS', 'PENALTY', 'INTEREST', 'REBATE', 'ROUNDING', 'OTHER')),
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

CREATE INDEX idx_tax_heads_code ON tax_heads(code);
CREATE INDEX idx_tax_heads_business_service ON tax_heads(business_service_code);
CREATE INDEX idx_tax_heads_category ON tax_heads(category);
CREATE INDEX idx_tax_heads_tenant ON tax_heads(tenant_id);
CREATE INDEX idx_tax_heads_active ON tax_heads(is_active);