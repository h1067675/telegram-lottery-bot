CREATE TABLE IF NOT EXISTS lotteries (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    creator_id          BIGINT NOT NULL REFERENCES users(id),
    receiver_id         BIGINT REFERENCES users(id),
    sectors_count       INT NOT NULL CHECK (sectors_count BETWEEN 4 AND 12),
    total_spins         INT NOT NULL CHECK (total_spins > 0),
    spins_left          INT NOT NULL,
    status              TEXT NOT NULL DEFAULT 'pending', -- pending, active, completed
    deep_link_token     TEXT UNIQUE NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at        TIMESTAMPTZ,
    final_notif_sent    BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX idx_lotteries_creator ON lotteries(creator_id);
CREATE INDEX idx_lotteries_receiver ON lotteries(receiver_id);
CREATE INDEX idx_lotteries_token ON lotteries(deep_link_token);
CREATE INDEX idx_lotteries_created ON lotteries(created_at);