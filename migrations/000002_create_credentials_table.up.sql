-- Create schema if it doesn't exist
CREATE SCHEMA IF NOT EXISTS partners;

-- Create the credentials table
CREATE TABLE partners.credentials (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    partner_code VARCHAR(20) UNIQUE NOT NULL REFERENCES partners.partners(code) ON DELETE CASCADE,
    client_id UUID DEFAULT NULL,
    client_secret VARCHAR(32) DEFAULT NULL,
    public_key TEXT DEFAULT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT NULL
);

CREATE UNIQUE INDEX credentials_client_id_key ON partners.credentials (client_id) WHERE client_id IS NOT NULL;
CREATE UNIQUE INDEX credentials_client_secret_key ON partners.credentials (client_secret) WHERE client_secret IS NOT NULL;
CREATE UNIQUE INDEX credentials_public_key ON partners.credentials (public_key) WHERE public_key IS NOT NULL;