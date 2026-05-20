-- Revert migration 000060: remove unified scope fix trigger, restore original triggers.
DROP TRIGGER IF EXISTS trg_vault_docs_scope_fix_insert ON vault_documents;
DROP FUNCTION IF EXISTS vault_docs_scope_fix();

-- Restore original agent null scope trigger (narrow UPDATE OF agent_id form from 000059).
DROP TRIGGER IF EXISTS trg_vault_docs_agent_null_scope ON vault_documents;
CREATE TRIGGER trg_vault_docs_agent_null_scope
    BEFORE UPDATE ON vault_documents
    FOR EACH ROW EXECUTE FUNCTION vault_docs_agent_null_scope_fix();
