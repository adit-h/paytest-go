-- Rolls back 001_init.up.sql. All payments and event records are lost; see data-model.md.
DROP TABLE IF EXISTS payments;
DROP TABLE IF EXISTS events;
