ALTER TABLE lotteries ADD COLUMN max_wins_per_day INT NOT NULL DEFAULT 0 CHECK (max_wins_per_day >= 0);
