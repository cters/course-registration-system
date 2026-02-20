-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_message (
        message_id UUID PRIMARY KEY,
        conversation_id UUID REFERENCES go_conversation(conversation_id) ON DELETE CASCADE,
        message_role VARCHAR(50) NOT NULL,
        message_content TEXT NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW() 
    );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_message;
-- +goose StatementEnd
