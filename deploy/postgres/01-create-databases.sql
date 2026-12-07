-- Runs once, when the Postgres data volume is first created.
-- One database per service: each service owns its data, and its owner role
CREATE DATABASE wallet;
CREATE DATABASE auth ;
CREATE DATABASE transfer; 