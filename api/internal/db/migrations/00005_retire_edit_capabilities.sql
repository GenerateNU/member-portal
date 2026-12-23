-- +goose Up
-- edit_capabilities let holders grant what they held. It is retired, not converted to grant_any_capability, which grants more.
WITH removed AS (
    DELETE FROM capability_grants WHERE capability = 'edit_capabilities'
    RETURNING user_id, capability, modifier
)
INSERT INTO capability_grant_events (user_id, capability, modifier, action, actor_kind, actor_id)
SELECT user_id, capability, modifier, 'revoked', 'system', NULL FROM removed;

-- +goose Down
