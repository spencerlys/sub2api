ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS exclude_injected_prompt_usage BOOLEAN NOT NULL DEFAULT FALSE;

COMMENT ON COLUMN groups.exclude_injected_prompt_usage IS
    'Subtract the calibrated token count of the system blocks injected on the Claude OAuth mimic path from client-visible and billed usage (see setting claude_oauth_injected_prompt_usage_offsets); default off';
