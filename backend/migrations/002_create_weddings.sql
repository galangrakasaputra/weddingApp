
CREATE TABLE IF NOT EXISTS weddings (
    id BIGSERIAL PRIMARY KEY,

    user_id BIGINT NOT NULL,

    -- Data pengantin pria dan wanita
    groom_bride JSONB NOT NULL DEFAULT '{}'::jsonb,

    -- Data orang tua kedua pengantin
    parents JSONB NOT NULL DEFAULT '{}'::jsonb,

    -- Kata pembuka untuk pengunjung
    opening_text TEXT,

    -- Galeri foto bersama
    gallery JSONB NOT NULL DEFAULT '[]'::jsonb,

    -- Kutipan berdasarkan kepercayaan dan lokasi penempatan
    religious_quotes JSONB NOT NULL DEFAULT '[]'::jsonb,

    -- Informasi rekening pengantin
    bank_accounts JSONB NOT NULL DEFAULT '[]'::jsonb,

    -- Path file lagu yang diunggah
    song_path VARCHAR(255),

    -- Jadwal acara pernikahan
    events JSONB NOT NULL DEFAULT '[]'::jsonb,

    -- Kata penutup untuk pengunjung
    closing_text TEXT,

    -- Status undangan
    status VARCHAR(20) NOT NULL DEFAULT 'draft',

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_weddings_user
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE,

    CONSTRAINT chk_weddings_status
        CHECK (status IN ('draft', 'published'))
);

CREATE INDEX IF NOT EXISTS idx_weddings_user_id
    ON weddings(user_id);

CREATE INDEX IF NOT EXISTS idx_weddings_status
    ON weddings(status);
