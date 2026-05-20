-- Migration 000059: Fix vault_documents scope consistency on agent deletion.
--
-- Root cause: a race between the vault enrichment worker (which concurrently
-- upserts documents for an agent) and the FK ON DELETE SET NULL cascade on
-- vault_documents.agent_id causes rows to end up with scope='personal' and
-- agent_id=NULL, violating the vault_documents_scope_consistency CHECK constraint.
--
-- Fix 1: Clean up any existing dirty rows.
UPDATE vault_documents
SET scope = 'shared'
WHERE scope = 'personal'
  AND agent_id IS NULL
  AND team_id IS NULL;

UPDATE vault_documents
SET scope = 'team'
WHERE scope = 'personal'
  AND agent_id IS NULL
  AND team_id IS NOT NULL;

-- Fix 2: Widen the agent_null_scope trigger from UPDATE OF agent_id to UPDATE
-- (all columns) and handle the case where a row already has agent_id=NULL but
-- scope='personal' (dirty row from a prior race condition).
CREATE OR REPLACE FUNCTION vault_docs_agent_null_scope_fix()
RETURNS TRIGGER AS $$
BEGIN
    -- Case 1: agent_id is being NULLed out (FK cascade from agent deletion).
    IF NEW.agent_id IS NULL AND OLD.agent_id IS NOT NULL THEN
        IF NEW.team_id IS NOT NULL THEN
            NEW.scope := 'team';
        ELSE
            NEW.scope := 'shared';
        END IF;
        RETURN NEW;
    END IF;
    -- Case 2: row already has agent_id=NULL but scope='personal' (dirty row
    -- left by a prior race). Fix scope on any subsequent UPDATE.
    IF NEW.agent_id IS NULL AND NEW.scope = 'personal' THEN
        IF NEW.team_id IS NOT NULL THEN
            NEW.scope := 'team';
        ELSE
            NEW.scope := 'shared';
        END IF;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Widen trigger from UPDATE OF agent_id to UPDATE (all columns).
DROP TRIGGER IF EXISTS trg_vault_docs_agent_null_scope ON vault_documents;
CREATE TRIGGER trg_vault_docs_agent_null_scope
    BEFORE UPDATE ON vault_documents
    FOR EACH ROW EXECUTE FUNCTION vault_docs_agent_null_scope_fix();
