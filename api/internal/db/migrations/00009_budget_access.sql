-- +goose Up
ALTER TABLE finance_budgets
    ADD COLUMN branch_id TEXT CONSTRAINT finance_budgets_branch_known REFERENCES branches (id),
    ADD COLUMN minimum_role TEXT NOT NULL DEFAULT 'member' CONSTRAINT finance_budgets_minimum_role_known
        CHECK (minimum_role IN ('member', 'lead', 'chief', 'director', 'executive_director'));
ALTER TABLE finance_budgets RENAME COLUMN team TO team_name;
ALTER TABLE finance_budgets ALTER COLUMN team_name DROP NOT NULL;

UPDATE finance_budgets SET branch_id = branches.id
FROM branches
WHERE lower(branches.name) = lower(finance_budgets.branch)
    OR (branches.id = 'org_strat' AND finance_budgets.branch = 'Organizational Strategy');

-- Without a branch, a budget is open to every branch, so only Shared may stay open to every role.
UPDATE finance_budgets SET minimum_role = CASE
    WHEN restricted OR (branch_id IS NULL AND branch <> 'Shared') THEN 'director'
    WHEN team_name = 'Chiefs' THEN 'chief'
    ELSE 'member'
END;
UPDATE finance_budgets SET team_name = NULL WHERE branch_id IS NULL OR team_name = 'Chiefs';

ALTER TABLE finance_budgets
    ALTER COLUMN minimum_role DROP DEFAULT,
    DROP COLUMN branch,
    DROP COLUMN restricted,
    ADD CONSTRAINT finance_budgets_team_needs_branch CHECK (team_name IS NULL OR branch_id IS NOT NULL);

DELETE FROM capability_grants WHERE capability = 'request_funds' AND modifier = 'use_restricted_budgets';

-- +goose Down
ALTER TABLE finance_budgets
    DROP CONSTRAINT finance_budgets_team_needs_branch,
    ADD COLUMN branch TEXT,
    ADD COLUMN restricted BOOLEAN NOT NULL DEFAULT false;
UPDATE finance_budgets SET
    restricted = minimum_role IN ('director', 'executive_director'),
    branch = coalesce(
        (SELECT CASE id WHEN 'org_strat' THEN 'Organizational Strategy' ELSE name END FROM branches WHERE id = branch_id),
        CASE WHEN minimum_role = 'member' THEN 'Shared' ELSE 'Management' END),
    team_name = coalesce(team_name, CASE minimum_role WHEN 'member' THEN 'Other' WHEN 'chief' THEN 'Chiefs' ELSE 'Director' END);
ALTER TABLE finance_budgets ALTER COLUMN branch SET NOT NULL, ALTER COLUMN team_name SET NOT NULL;
ALTER TABLE finance_budgets RENAME COLUMN team_name TO team;
ALTER TABLE finance_budgets DROP COLUMN branch_id, DROP COLUMN minimum_role;
