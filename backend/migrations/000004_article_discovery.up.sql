ALTER TABLE articles ADD COLUMN content_language text NOT NULL DEFAULT 'en', ADD COLUMN content_modified_at timestamptz;
INSERT INTO cache_invalidation_jobs(id,attempts,available_at,last_error) VALUES ('18e5f346-96f6-4f2e-8df0-8266df85328d',0,now(),'');
