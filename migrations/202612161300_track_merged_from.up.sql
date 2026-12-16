-- Remember which idea a merged vote or comment came from, so a merge can be undone.
ALTER TABLE post_votes ADD COLUMN IF NOT EXISTS merged_from_id INT NULL REFERENCES posts(id) ON DELETE SET NULL;
ALTER TABLE comments ADD COLUMN IF NOT EXISTS merged_from_id INT NULL REFERENCES posts(id) ON DELETE SET NULL;

-- Merges made before this: the copies carry the idea's number in their text. A copied
-- comment must also match its source's author, time and text, so a typed look-alike is not linked.
UPDATE comments c SET merged_from_id = p.id
FROM posts p
WHERE p.original_id = c.post_id AND p.tenant_id = c.tenant_id
  AND ((c.user_id = p.user_id AND c.content LIKE 'Merged from duplicate [#' || p.number || ': %')
    OR EXISTS (SELECT 1 FROM comments s WHERE s.post_id = p.id AND s.user_id = c.user_id AND s.created_at = c.created_at
               AND c.content = s.content || E'\n\n' || '*(from duplicate #' || p.number || ')*'));

-- Merged votes were written within moments of the description copy.
UPDATE post_votes v SET merged_from_id = p.id
FROM posts p
JOIN comments c ON c.merged_from_id = p.id AND c.post_id = p.original_id AND c.content LIKE 'Merged from duplicate [#%'
JOIN post_votes pv ON pv.post_id = p.id
WHERE v.post_id = p.original_id AND v.tenant_id = p.tenant_id AND v.user_id = pv.user_id
  AND v.created_at BETWEEN c.created_at AND c.created_at + INTERVAL '5 seconds';
