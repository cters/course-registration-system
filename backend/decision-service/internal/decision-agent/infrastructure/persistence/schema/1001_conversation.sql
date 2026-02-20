-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_conversation (
        conversation_id UUID PRIMARY KEY,
        conversation_name VARCHAR(100),
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW() 
    );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_conversation;
-- +goose StatementEnd
