-- ============================================================
-- Migration 000064: Engineering Drive Document Bindings
-- ============================================================

CREATE TABLE engineering_drive_doc (
    id TEXT PRIMARY KEY DEFAULT gen_random_uuid()::text,
    document_id TEXT NOT NULL UNIQUE REFERENCES engineering_task_document(id) ON DELETE CASCADE,
    drive_file_id TEXT NOT NULL,
    drive_mime TEXT,
    drive_url TEXT,
    embed_url TEXT,
    thumbnail_url TEXT,
    owner_email TEXT,
    drive_modified TIMESTAMPTZ,
    last_synced_at TIMESTAMPTZ,
    sync_error TEXT,
    raw JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX idx_drive_doc_document ON engineering_drive_doc(document_id);
CREATE INDEX idx_drive_doc_file_id ON engineering_drive_doc(drive_file_id);
