-- +goose Up
CREATE TABLE messages (

    id SERIAL PRIMARY KEY,
    chat_id INTEGER NOT NULL,
    text VARCHAR(5000) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT now(),

    CONSTRAINT fk_chat
        FOREIGN KEY(chat_id)
        REFERENCES chats(id)
        ON DELETE CASCADE
);

CREATE INDEX idx_messages_chat_id_created_at
    ON messages(chat_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS messages;
