-- Migration 000060: Fix vault_documents scope consistency on INSERT.
--
-- PostgreSQL does not support DEFERRABLE CHECK constraints.
-- Instead, add a BEFORE INSERT trigger that auto-corrects scope='personal'
-- rows being inserted with agent_id=NULL (caused by the FK ON DELETE SET NULL
-- cascade firing between the UpsertDocument INSERT resolution and execution).
--
-- Also add a BEFORE INSERT trigger to handle the scope fix on insert,
-- mirroring the existing BEFORE UPDATE trigger.

CREATE OR REPLACE FUNCTION vault_docs_scope_fix()
RETURNS TRIGGER AS $$
BEGIN
    -- Fix scope='personal' with agent_id=NULL on INSERT or UPDATE.
    -- This handles the race where the FK cascade NULLs agent_id between
    -- when UpsertDocument resolves the agent_id and when the INSERT executes.
    IF NEW.agent_id IS NULL AND NEW.scope = 'personal' THEN
        IF NEW.team_id IS NOT NULL THEN
            NEW.scope := 'team';
        ELSE
            NEW.scope := 'shared';
        END IF;
    END IF;
    -- Fix scope='team' with team_id=NULL on INSERT or UPDATE.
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

-- Add BEFORE INSERT trigger to auto-fix scope before constraint evaluation.
DROP TRIGGER IF EXISTS trg_vault_docs_scope_fix_insert ON vault_documents;
CREATE TRIGGER trg_vault_docs_scope_fix_insert
    BEFORE INSERT ON vault_documents
    FOR EACH ROW EXECUTE FUNCTION vault_docs_scope_fix();

-- Replace the existing UPDATE trigger to use the same unified function.
DROP TRIGGER IF EXISTS trg_vault_docs_agent_null_scope ON vault_documents;
CREATE TRIGGER trg_vault_docs_agent_null_scope
    BEFORE UPDATE ON vault_documents
    FOR EACH ROW EXECUTE FUNCTION vault_docs_scope_fix();
