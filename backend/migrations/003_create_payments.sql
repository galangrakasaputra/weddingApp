CREATE TABLE IF NOT EXISTS payments (
    id BIGSERIAL PRIMARY KEY,

    wedding_id BIGINT NOT NULL UNIQUE,

    status BOOLEAN NOT NULL DEFAULT FALSE,

    paid_at TIMESTAMPTZ NULL,

    CONSTRAINT fk_payments_wedding
        FOREIGN KEY (wedding_id)
        REFERENCES weddings(id)
        ON DELETE CASCADE
);