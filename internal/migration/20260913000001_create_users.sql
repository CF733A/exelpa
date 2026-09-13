-- +goose Up
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL
);

INSERT INTO users (username, password_hash) VALUES
    ('aleksey', '$2a$10$YO165HPCOEyKKeE3g9z6hO.4P6dCQ7hS97/31XkrfzcPPee/3ISki');

-- +goose Down
DROP TABLE users;
