-- +goose Up
-- +goose StatementBegin

-- Tenants table with all columns consolidated
CREATE TABLE IF NOT EXISTS tenants (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    
    -- Core identity
    slug TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'active',
    
    -- Contact information
    address TEXT,
    phone TEXT,
    
    -- Ownership
    owner_id INTEGER REFERENCES users(id),
    
    -- Subscription & billing
    plan TEXT DEFAULT 'trial',
    trial_starts_at DATETIME,
    trial_ends_at DATETIME,
    
    -- Custom domain support (Phase 1 - MVP)
    custom_domain TEXT UNIQUE,
    custom_domain_verified INTEGER DEFAULT 0,
    custom_domain_verification_token TEXT,
    custom_domain_verified_at DATETIME,
    
    -- Advanced domain features (Phase 2-3 - Future)
    domain_redirect_mode TEXT DEFAULT 'subdomain',
    custom_ssl_certificate TEXT,
    custom_ssl_key TEXT,
    ssl_renewal_date DATETIME,
    
    -- White-label features (Enterprise)
    is_white_label INTEGER DEFAULT 0,
    white_label_config TEXT,
    
    -- Timestamps
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_tenants_slug ON tenants(slug);
CREATE INDEX IF NOT EXISTS idx_tenants_status ON tenants(status);
CREATE INDEX IF NOT EXISTS idx_tenants_custom_domain ON tenants(custom_domain) WHERE custom_domain IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_tenants_white_label ON tenants(is_white_label) WHERE is_white_label = 1;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_tenants_white_label;
DROP INDEX IF EXISTS idx_tenants_custom_domain;
DROP INDEX IF EXISTS idx_tenants_status;
DROP INDEX IF EXISTS idx_tenants_slug;
DROP TABLE IF EXISTS tenants;

-- +goose StatementEnd
