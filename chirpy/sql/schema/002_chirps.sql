-- +goose up
CREATE TABLE chirps (
    id UUID PRIMARY KEY,
    create_at Timestamp NOT NULL,
    update_at Timestamp NOT NULL,
    body TEXT NOT NULL,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL
);

-- +goose down
DROP TABLE chirps;