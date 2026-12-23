-- +goose Up
UPDATE users SET expires_at = NULL
WHERE expires_at IS NOT NULL AND EXISTS (
    SELECT 1 FROM capability_grants g
    WHERE g.user_id = users.id AND g.modifier = '' AND g.capability IN ('access_admin', 'grant_any_capability')
);

-- +goose Down
