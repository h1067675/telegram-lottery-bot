CREATE TABLE IF NOT EXISTS fulfillment_requests (
    id              BIGSERIAL PRIMARY KEY,
    spin_result_id  BIGINT NOT NULL REFERENCES spin_results(id),
    lottery_id      UUID NOT NULL REFERENCES lotteries(id),
    status          TEXT NOT NULL DEFAULT 'pending', -- pending, confirmed, declined, auto_confirmed
    requested_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    responded_at    TIMESTAMPTZ,
    auto_confirm_at TIMESTAMPTZ NOT NULL -- Вычисляется в Go при создании
);

CREATE INDEX idx_fulfillment_status ON fulfillment_requests(status);
CREATE INDEX idx_fulfillment_auto ON fulfillment_requests(auto_confirm_at)
    WHERE status = 'pending';
CREATE UNIQUE INDEX idx_fulfillment_spin ON fulfillment_requests(spin_result_id);