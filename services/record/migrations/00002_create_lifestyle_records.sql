-- +goose Up
CREATE TABLE lifestyle_records (
    user_id     uuid NOT NULL,
    recorded_on date NOT NULL,
    exercise    text NOT NULL CHECK (exercise IN ('low', 'normal', 'high')),
    meal        text NOT NULL CHECK (meal IN ('low', 'normal', 'high')),
    sleep       text NOT NULL CHECK (sleep IN ('low', 'normal', 'high')),
    snack       text NOT NULL CHECK (snack IN ('none', 'low', 'high')),
    stress      text NOT NULL CHECK (stress IN ('low', 'normal', 'high')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, recorded_on)
);

-- +goose Down
DROP TABLE lifestyle_records;
