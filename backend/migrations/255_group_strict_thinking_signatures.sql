ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS strict_thinking_signatures BOOLEAN NOT NULL DEFAULT FALSE;

COMMENT ON COLUMN groups.strict_thinking_signatures IS
    'When an Anthropic thinking-signature 400 arrives, skip the signature rectifier and return the upstream 400 unless every thinking signature in the request was issued by this gateway';
