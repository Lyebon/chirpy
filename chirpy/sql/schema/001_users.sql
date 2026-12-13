-- +goose up
CREATE TABLE users (
    id UUID PRIMARY KEY,
    create_at Timestamp NOT NULL,
    update_at Timestamp NOT NULL,
    email TEXT NOT NULL UNIQUE
);

-- +goose down
DROP TABLE users;