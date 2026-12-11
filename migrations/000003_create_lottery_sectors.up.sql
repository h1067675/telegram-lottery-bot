CREATE TABLE IF NOT EXISTS lottery_sectors (
    id              BIGSERIAL PRIMARY KEY,
    lottery_id      UUID NOT NULL REFERENCES lotteries(id) ON DELETE CASCADE,
    position        INT NOT NULL,
    prize_name      TEXT NOT NULL,
    is_free_spin    BOOLEAN NOT NULL DEFAULT FALSE,
    UNIQUE (lottery_id, position)
);

CREATE INDEX idx_lottery_sectors_lottery ON lottery_sectors(lottery_id);