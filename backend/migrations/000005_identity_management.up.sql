ALTER TABLE users ADD COLUMN display_name text NOT NULL DEFAULT '',ADD COLUMN email text NOT NULL DEFAULT '',ADD COLUMN deleted boolean NOT NULL DEFAULT false,ADD COLUMN must_change_password boolean NOT NULL DEFAULT false;
ALTER TABLE roles ADD COLUMN normalized_name text,ADD COLUMN description text NOT NULL DEFAULT '';
UPDATE roles SET normalized_name=lower(trim(name));
ALTER TABLE roles ALTER COLUMN normalized_name SET NOT NULL;
CREATE UNIQUE INDEX role_normalized_name ON roles(normalized_name);
