-- Revert to the migration 000060 versions of both trigger functions.
CREATE OR REPLACE FUNCTION vault_docs_scope_fix()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.agent_id IS NULL AND NEW.scope = 'personal' THEN
        IF NEW.team_id IS NOT NULL THEN
            NEW.scope := 'team';
        ELSE
            NEW.scope := 'shared';
        END IF;
    END IF;
    IF NEW.team_id IS NULL AND NEW.scope = 'team' THEN
        IF NEW.agent_id IS NOT NULL THEN
            NEW.scope := 'personal';
        ELSE
            NEW.scope := 'shared';
        END IF;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Revert vault_docs_team_null_scope_fix to original (no agent_id check).
CREATE OR REPLACE FUNCTION vault_docs_team_null_scope_fix()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.team_id IS NULL AND OLD.team_id IS NOT NULL THEN
        NEW.scope := 'personal';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
