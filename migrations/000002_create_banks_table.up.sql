CREATE TABLE banks (
    id   UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(200) NOT NULL,
    type VARCHAR(20)  NOT NULL CHECK (type IN ('PRIVATE', 'GOVERNMENT'))
);
