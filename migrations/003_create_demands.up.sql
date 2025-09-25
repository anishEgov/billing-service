CREATE TABLE demands (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    business_service_code VARCHAR(32) NOT NULL REFERENCES business_services(code),
    period_from DATE NOT NULL,
    period_to DATE NOT NULL,
    consumer_code VARCHAR(64) NOT NULL,
    payer JSONB,
    status VARCHAR(20) DEFAULT 'ACTIVE' CHECK (status IN ('DRAFT', 'ACTIVE', 'FROZEN', 'CANCELLED')),
    meta JSONB,
    version INTEGER DEFAULT 1,
    tenant_id VARCHAR(64) NOT NULL,
    created_by VARCHAR(64) NOT NULL,
    created_time TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    last_modified_by VARCHAR(64),
    last_modified_time TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    CONSTRAINT chk_period_order CHECK (period_from <= period_to)
);

CREATE TABLE line_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    demand_id UUID NOT NULL REFERENCES demands(id) ON DELETE CASCADE,
    tax_head_code VARCHAR(64) NOT NULL REFERENCES tax_heads(code),
    amount DECIMAL(15,2) NOT NULL,
    collection_amount DECIMAL(15,2) DEFAULT 0,
    metadata JSONB,
    tenant_id VARCHAR(64) NOT NULL,
    created_by VARCHAR(64) NOT NULL,
    created_time TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    last_modified_by VARCHAR(64),
    last_modified_time TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    CONSTRAINT chk_collection_amount_positive CHECK (collection_amount >= 0),
    CONSTRAINT chk_collection_within_amount CHECK (
        (amount >= 0 AND collection_amount <= amount) OR
        (amount < 0 AND collection_amount = 0)
    )
);

CREATE INDEX idx_demands_business_service ON demands(business_service_code);
CREATE INDEX idx_demands_consumer ON demands(consumer_code);
CREATE INDEX idx_demands_status ON demands(status);
CREATE INDEX idx_demands_tenant ON demands(tenant_id);
CREATE INDEX idx_demands_period ON demands(period_from, period_to);
CREATE INDEX idx_demands_created_time ON demands(created_time);

CREATE INDEX idx_line_items_demand ON line_items(demand_id);
CREATE INDEX idx_line_items_tax_head ON line_items(tax_head_code);
CREATE INDEX idx_line_items_tenant ON line_items(tenant_id);

CREATE UNIQUE INDEX idx_demand_tax_head_unique ON line_items(demand_id, tax_head_code);