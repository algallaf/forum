-- +goose Up
CREATE TABLE users (
    user_id integer primary key AUTOINCREMENT,
    email text unique not null,
    username text not null,
    password_hash text not null,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP 
);
INSERT INTO users (email, username, password_hash) VALUES
    ('alice@example.com', 'alice', '$2a$10$examplehashvalue1234567890abcdefg'),
    ('bob@example.com', 'bob', '$2a$10$examplehashvalue1234567890abcdefh'),
    ('carol@example.com', 'carol_dev', '$2a$10$examplehashvalue1234567890abcdefi'),
    ('dave@example.com', 'dave99', '$2a$10$examplehashvalue1234567890abcdefj'),
    ('eve@example.com', 'eve_the_great', '$2a$10$examplehashvalue1234567890abcdefk');
-- +goose Down
drop table users;
