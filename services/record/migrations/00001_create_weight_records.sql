-- +goose Up
CREATE TABLE weight_records (
    id          uuid PRIMARY KEY,
    user_id     uuid NOT NULL,
    weight_kg   numeric(4, 1) NOT NULL CHECK (weight_kg > 0),
    measured_at timestamptz NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX weight_records_history_idx ON weight_records (user_id, measured_at DESC, id DESC);

-- +goose Down
DROP TABLE weight_records;
