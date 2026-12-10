-- +goose Up

-- Cornerstone posts are the foundational pieces: listed first on /writing.
-- A cornerstone post can also be pinned to the landing page; the CHECK keeps
-- a pin from outliving the cornerstone flag it depends on.
ALTER TABLE posts ADD COLUMN cornerstone INTEGER NOT NULL DEFAULT 0;
ALTER TABLE posts ADD COLUMN pinned INTEGER NOT NULL DEFAULT 0
    CHECK (pinned = 0 OR cornerstone = 1);

-- +goose Down
ALTER TABLE posts DROP COLUMN pinned;
ALTER TABLE posts DROP COLUMN cornerstone;
