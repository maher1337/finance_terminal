-- Initial migration: enable extensions we rely on as features land.
-- pgcrypto provides gen_random_uuid() for identifier generation in later phases.
CREATE EXTENSION IF NOT EXISTS pgcrypto;
