CREATE TABLE admin_audit_events(id uuid PRIMARY KEY,actor_id uuid REFERENCES users(id) ON DELETE RESTRICT,action text NOT NULL,target_id uuid,outcome text NOT NULL,request_id text NOT NULL,created_at timestamptz NOT NULL);
CREATE INDEX audit_created ON admin_audit_events(created_at,id);
CREATE TABLE assets(id uuid PRIMARY KEY,storage_key text NOT NULL UNIQUE,url text NOT NULL,content_type text NOT NULL,size bigint NOT NULL CHECK(size>0),created_at timestamptz NOT NULL);
CREATE TABLE publishing_jobs(id uuid PRIMARY KEY,generation uuid NOT NULL,requested_at timestamptz NOT NULL,available_at timestamptz NOT NULL,lease_until timestamptz,attempts integer NOT NULL,status text NOT NULL,last_error text NOT NULL);
