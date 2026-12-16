-- Shown as "Merged": merged ideas are not always duplicates. The slug stays
-- 'duplicate' for the API and webhooks; a label an admin renamed is left alone.
UPDATE statuses SET label = 'Merged' WHERE slug = 'duplicate' AND label = 'Duplicate';
