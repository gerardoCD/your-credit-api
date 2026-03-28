CREATE TABLE credits (
    id          UUID         PRIMARY KEY DEFAULT uuid_generate_v4(),
    client_id   UUID         NOT NULL REFERENCES clients(id) ON DELETE RESTRICT,
    bank_id     UUID         NOT NULL REFERENCES banks(id) ON DELETE RESTRICT,
    min_payment DECIMAL(15,2) NOT NULL CHECK (min_payment > 0),
    max_payment DECIMAL(15,2) NOT NULL CHECK (max_payment > 0),
    term_months INTEGER      NOT NULL CHECK (term_months > 0),
    credit_type VARCHAR(20)  NOT NULL CHECK (credit_type IN ('AUTO', 'MORTGAGE', 'COMMERCIAL')),
    status      VARCHAR(20)  NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED')),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CONSTRAINT credits_payment_range CHECK (min_payment <= max_payment)
);

CREATE INDEX idx_credits_client_id  ON credits(client_id);
CREATE INDEX idx_credits_bank_id    ON credits(bank_id);
CREATE INDEX idx_credits_status     ON credits(status);
CREATE INDEX idx_credits_created_at ON credits(created_at DESC);
