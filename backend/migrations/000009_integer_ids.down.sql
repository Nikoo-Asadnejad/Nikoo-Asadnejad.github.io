-- The old UUID identities are not reversible after new integer IDs have been issued.
DO $$ BEGIN RAISE EXCEPTION 'Integer IDs require a reviewed data-preserving rollback; restore a backup or migrate forward'; END $$;
