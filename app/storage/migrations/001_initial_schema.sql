CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS installations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    installation_id BIGINT NOT NULL UNIQUE,
    account_id BIGINT NOT NULL,
    account_login VARCHAR(255) NOT NULL,
    account_type VARCHAR(50) NOT NULL,
    permissions JSONB,
    events JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    event_type VARCHAR(100) NOT NULL,
    resource_type VARCHAR(100) NOT NULL,
    resource_id VARCHAR(255),
    installation_id BIGINT,
    action VARCHAR(100) NOT NULL,
    status VARCHAR(50) NOT NULL,
    message TEXT,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS releases (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    repository_id BIGINT NOT NULL,
    repository_name VARCHAR(255) NOT NULL,
    owner_login VARCHAR(255) NOT NULL,
    tag_name VARCHAR(255) NOT NULL,
    target_commitish VARCHAR(255),
    installation_id BIGINT,
    validation_status VARCHAR(50),
    validation_message TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(repository_id, tag_name)
);

CREATE TABLE IF NOT EXISTS deployments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    repository_id BIGINT NOT NULL,
    repository_name VARCHAR(255) NOT NULL,
    owner_login VARCHAR(255) NOT NULL,
    ref VARCHAR(255) NOT NULL,
    sha VARCHAR(40),
    environment VARCHAR(255) NOT NULL,
    installation_id BIGINT,
    authorization_status VARCHAR(50),
    authorization_message TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_installations_installation_id ON installations(installation_id);
CREATE INDEX IF NOT EXISTS idx_installations_account_id ON installations(account_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_event_type ON audit_logs(event_type);
CREATE INDEX IF NOT EXISTS idx_audit_logs_resource_type ON audit_logs(resource_type);
CREATE INDEX IF NOT EXISTS idx_audit_logs_installation_id ON audit_logs(installation_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_releases_repository_id ON releases(repository_id);
CREATE INDEX IF NOT EXISTS idx_releases_tag_name ON releases(tag_name);
CREATE INDEX IF NOT EXISTS idx_deployments_repository_id ON deployments(repository_id);
CREATE INDEX IF NOT EXISTS idx_deployments_ref ON deployments(ref);
CREATE INDEX IF NOT EXISTS idx_deployments_environment ON deployments(environment);
CREATE INDEX IF NOT EXISTS idx_deployments_installation_id ON deployments(installation_id);