DROP INDEX IF EXISTS idx_order_status_emails_retryable;

ALTER TABLE order_status_emails
    DROP COLUMN IF EXISTS send_started_at;

CREATE INDEX IF NOT EXISTS idx_order_status_emails_unsent
    ON order_status_emails (order_id)
    WHERE sent_at IS NULL;
