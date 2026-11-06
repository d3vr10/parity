-- One Postgres instance; one database and role per service (pilot).
CREATE DATABASE identity_db;
CREATE USER identity WITH PASSWORD 'identity';
GRANT ALL PRIVILEGES ON DATABASE identity_db TO identity;
\c identity_db
GRANT ALL ON SCHEMA public TO identity;

CREATE DATABASE profiles_db;
CREATE USER profiles WITH PASSWORD 'profiles';
GRANT ALL PRIVILEGES ON DATABASE profiles_db TO profiles;
\c profiles_db
GRANT ALL ON SCHEMA public TO profiles;

CREATE DATABASE matching_db;
CREATE USER matching WITH PASSWORD 'matching';
GRANT ALL PRIVILEGES ON DATABASE matching_db TO matching;
\c matching_db
GRANT ALL ON SCHEMA public TO matching;

CREATE DATABASE calls_db;
CREATE USER calls WITH PASSWORD 'calls';
GRANT ALL PRIVILEGES ON DATABASE calls_db TO calls;
\c calls_db
GRANT ALL ON SCHEMA public TO calls;

CREATE DATABASE chat_db;
CREATE USER chat WITH PASSWORD 'chat';
GRANT ALL PRIVILEGES ON DATABASE chat_db TO chat;
\c chat_db
GRANT ALL ON SCHEMA public TO chat;

CREATE DATABASE moderation_db;
CREATE USER moderation WITH PASSWORD 'moderation';
GRANT ALL PRIVILEGES ON DATABASE moderation_db TO moderation;
\c moderation_db
GRANT ALL ON SCHEMA public TO moderation;

CREATE DATABASE presence_db;
CREATE USER presence WITH PASSWORD 'presence';
GRANT ALL PRIVILEGES ON DATABASE presence_db TO presence;
\c presence_db
GRANT ALL ON SCHEMA public TO presence;
