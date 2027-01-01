-- send_started_at marks that SMTP delivery may already have accepted the message.
-- A started send is never retried, so a crash cannot mail the same status twice.
ALTER TABLE order_status_emails
    ADD COLUMN IF NOT EXISTS send_started_at TIMESTAMPTZ;

DROP INDEX IF EXISTS idx_order_status_emails_unsent;

CREATE INDEX IF NOT EXISTS idx_order_status_emails_retryable
    ON order_status_emails (order_id)
    WHERE sent_at IS NULL AND send_started_at IS NULL;
