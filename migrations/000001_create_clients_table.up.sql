CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE clients (
    id         UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    full_name  VARCHAR(200) NOT NULL,
    email      VARCHAR(255) NOT NULL UNIQUE,
    birth_date DATE         NOT NULL,
    country    VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_clients_email ON clients(email);
