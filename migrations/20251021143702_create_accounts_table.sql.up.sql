CREATE TABLE IF NOT EXISTS accounts (
    account_id BIGSERIAL PRIMARY KEY,
    document_number VARCHAR(255) NOT NULL UNIQUE
);

CREATE INDEX idx_accounts_document_number ON accounts(document_number);
