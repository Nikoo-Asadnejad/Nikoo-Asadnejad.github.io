-- Down migration refuses to discard independent contacts/links or owner-specific references.
-- Export or explicitly reconcile shared roots before reverting this domain-boundary migration.
DO $$ BEGIN RAISE EXCEPTION 'Contacts/Links migration requires a reviewed data-preserving rollback; restore backup or migrate forward'; END $$;
