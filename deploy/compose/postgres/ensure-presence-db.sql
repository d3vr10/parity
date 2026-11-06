-- Idempotent: safe on volumes created before presence_db was added to init-databases.sql.
SELECT 'CREATE DATABASE presence_db' WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = 'presence_db')\gexec
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'presence') THEN
    CREATE USER presence WITH PASSWORD 'presence';
  END IF;
END
$$;
GRANT ALL PRIVILEGES ON DATABASE presence_db TO presence;
\c presence_db
GRANT ALL ON SCHEMA public TO presence;
