CREATE TABLE IF NOT EXISTS spin_results (
    id              BIGSERIAL PRIMARY KEY,
    lottery_id      UUID NOT NULL REFERENCES lotteries(id),
    spin_number     INT NOT NULL,
    sector_id       BIGINT NOT NULL REFERENCES lottery_sectors(id),
    prize_name      TEXT NOT NULL,
    is_free_spin    BOOLEAN NOT NULL,
    target_angle    DOUBLE PRECISION NOT NULL,
    confirmed       BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_spin_results_lottery ON spin_results(lottery_id);
CREATE UNIQUE INDEX idx_spin_results_lottery_number ON spin_results(lottery_id, spin_number);