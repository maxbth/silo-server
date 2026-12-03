-- +goose Up
-- What a live request target shows on its router's step, as its router plugin
-- words it (request_router.v1 RequestRouterWording and TargetStatus.wording):
-- the step's name, a short label such as "Searching" or "Not out yet", and a
-- one-sentence detail. Empty means the client's own words. Written whenever the
-- plugin answers for a queued or downloading target, and cleared when the
-- target completes or fails. Like the download progress columns, a write
-- leaves updated_at alone.
ALTER TABLE media_request_targets
    ADD COLUMN wording_step text NOT NULL DEFAULT '',
    ADD COLUMN wording_label text NOT NULL DEFAULT '',
    ADD COLUMN wording_detail text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE media_request_targets
    DROP COLUMN wording_detail,
    DROP COLUMN wording_label,
    DROP COLUMN wording_step;
