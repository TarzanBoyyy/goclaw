-- Migration 000061: Fix vault_documents scope consistency on team deletion.
--
-- Root cause: two BEFORE UPDATE triggers fire in alphabetical order when the
-- agent_teams FK ON DELETE CASCADE NULLs vault_documents.team_id:
--
--   1. trg_vault_docs_agent_null_scope  → vault_docs_scope_fix()
--      Correctly sets scope='shared' when team_id=NULL and agent_id=NULL.
--
--   2. trg_vault_docs_team_null_scope   → vault_docs_team_null_scope_fix()
--      Blindly sets scope='personal' when team_id goes NULL, WITHOUT checking
--      whether agent_id is also NULL. This overrides fix #1 and leaves the row
--      with scope='personal', agent_id=NULL, team_id=NULL — violating the CHECK.
--
-- Fix 1: Clean up any existing dirty rows.
UPDATE vault_documents
SET scope = 'shared'
WHERE scope = 'personal'
  AND agent_id IS NULL
  AND team_id IS NULL;

-- Fix 2: Fix vault_docs_team_null_scope_fix() to check agent_id before
-- setting scope='personal'. If agent_id is also NULL, set scope='shared'.
CREATE OR REPLACE FUNCTION vault_docs_team_null_scope_fix()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.team_id IS NULL AND OLD.team_id IS NOT NULL THEN
        IF NEW.agent_id IS NOT NULL THEN
            NEW.scope := 'personal';
        ELSE
            NEW.scope := 'shared';
        END IF;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Fix 3: Extend vault_docs_scope_fix() to also handle fully orphaned rows
-- (scope not 'shared'/'custom' but both FKs NULL) as a safety net.
CREATE OR REPLACE FUNCTION vault_docs_scope_fix()
RETURNS TRIGGER AS $$
BEGIN
    -- Fix scope='personal' with agent_id=NULL on INSERT or UPDATE.
    IF NEW.agent_id IS NULL AND NEW.scope = 'personal' THEN
        IF NEW.team_id IS NOT NULL THEN
            NEW.scope := 'team';
        ELSE
            NEW.scope := 'shared';
        END IF;
        RETURN NEW;
    END IF;
    -- Fix scope='team' with team_id=NULL on INSERT or UPDATE.
    IF NEW.team_id IS NULL AND NEW.scope = 'team' THEN
        IF NEW.agent_id IS NOT NULL THEN
            NEW.scope := 'personal';
        ELSE
            NEW.scope := 'shared';
        END IF;
        RETURN NEW;
    END IF;
    -- Safety net: fully orphaned row with invalid scope.
    IF NEW.agent_id IS NULL AND NEW.team_id IS NULL AND NEW.scope NOT IN ('shared', 'custom') THEN
        NEW.scope := 'shared';
        RETURN NEW;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
