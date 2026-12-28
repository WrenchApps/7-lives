\getenv kc_password KC_DB_PASSWORD
SELECT format('CREATE ROLE seven_keycloak LOGIN PASSWORD %L', :'kc_password')
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname='seven_keycloak') \gexec
SELECT 'CREATE DATABASE seven_keycloak OWNER seven_keycloak'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname='seven_keycloak') \gexec
REVOKE ALL ON DATABASE seven_keycloak FROM PUBLIC;
