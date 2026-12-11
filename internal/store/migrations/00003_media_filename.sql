-- +goose Up

-- Documents (PDF, Word, Excel, PowerPoint, OpenDocument) download under the
-- name they were uploaded with, cleaned by the server. Images leave it empty.
ALTER TABLE media ADD COLUMN filename TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE media DROP COLUMN filename;
