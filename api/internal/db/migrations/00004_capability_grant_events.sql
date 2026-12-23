-- +goose Up
-- actor_kind 'member' with a NULL actor_id means the member who made the change has since been deleted.
ALTER TABLE capability_grants ADD COLUMN granted_by_kind TEXT NOT NULL DEFAULT 'member';
-- Until now only seeding wrote grants without a granter.
UPDATE capability_grants SET granted_by_kind = 'system' WHERE granted_by IS NULL;
ALTER TABLE capability_grants
    ALTER COLUMN granted_by_kind DROP DEFAULT,
    ADD CONSTRAINT capability_grants_granted_by_kind_known CHECK (granted_by_kind IN ('member', 'system')),
    ADD CONSTRAINT capability_grants_system_has_no_member CHECK (granted_by_kind = 'member' OR granted_by IS NULL);

CREATE TABLE capability_grant_events (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    capability  TEXT        NOT NULL,
    modifier    TEXT        NOT NULL DEFAULT '',
    action      TEXT        NOT NULL CONSTRAINT capability_grant_events_action_known
                                CHECK (action IN ('granted', 'revoked')),
    actor_kind  TEXT        NOT NULL CONSTRAINT capability_grant_events_actor_kind_known
                                CHECK (actor_kind IN ('member', 'system')),
    actor_id    BIGINT      REFERENCES users (id) ON DELETE SET NULL,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT capability_grant_events_system_has_no_member CHECK (actor_kind = 'member' OR actor_id IS NULL)
);

CREATE INDEX capability_grant_events_user_newest_first ON capability_grant_events (user_id, id DESC);

INSERT INTO capability_grant_events (user_id, capability, modifier, action, actor_kind, actor_id, occurred_at)
SELECT user_id, capability, modifier, 'granted', granted_by_kind, granted_by, granted_at
FROM capability_grants
ORDER BY granted_at, user_id, capability, modifier;

-- +goose Down
DROP TABLE capability_grant_events;
ALTER TABLE capability_grants DROP COLUMN granted_by_kind;
