-- Revert migration 000059: restore original narrow trigger.
CREATE OR REPLACE FUNCTION vault_docs_agent_null_scope_fix()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.agent_id IS NULL AND OLD.agent_id IS NOT NULL AND NEW.team_id IS NULL THEN
        NEW.scope := 'shared';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_vault_docs_agent_null_scope ON vault_documents;
CREATE TRIGGER trg_vault_docs_agent_null_scope
    BEFORE UPDATE OF agent_id ON vault_documents
    FOR EACH ROW EXECUTE FUNCTION vault_docs_agent_null_scope_fix();
