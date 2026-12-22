CREATE TABLE IF NOT EXISTS comments (
    id BIGSERIAL PRIMARY KEY,

    wedding_id BIGINT NOT NULL,

    message TEXT NOT NULL,

    reply_id BIGINT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_comments_wedding
        FOREIGN KEY (wedding_id)
        REFERENCES weddings(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_comments_reply
        FOREIGN KEY (reply_id)
        REFERENCES comments(id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_comments_wedding_id
ON comments(wedding_id);

CREATE INDEX IF NOT EXISTS idx_comments_reply_id
ON comments(reply_id);