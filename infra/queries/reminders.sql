-- name: ListDraftsNeedingEmail :many
-- Drafts idle since idle_before that have not been emailed yet, and whose email was not given up.
SELECT o.id
FROM orders o
WHERE
    o.status = 'DRAFT'
    AND o.draft_email_sent_at IS NULL
    AND o.email_failures < @max_email_attempts
    AND (o.payment_pending_at IS NULL OR o.payment_pending_at <= CAST(@payment_pending_before AS INTEGER))
    AND o.updated_at <= @idle_before
ORDER BY o.updated_at, o.id
LIMIT @max_fetch;

-- name: GetDraftNeedingEmail :one
-- One draft of ListDraftsNeedingEmail, if it still needs the email.
SELECT
    s.email,
    s.first_name
FROM orders o
JOIN submissions s ON s.id = o.submission_id
WHERE
    o.id = @id
    AND o.status = 'DRAFT'
    AND o.draft_email_sent_at IS NULL
    AND (o.payment_pending_at IS NULL OR o.payment_pending_at <= CAST(@payment_pending_before AS INTEGER))
    AND o.updated_at <= @idle_before;

-- name: MarkDraftEmailSent :execrows
-- Marks the draft before its email is sent, re-checking ListDraftsNeedingEmail so an edit, a payment
-- or another job that landed meanwhile stops the email. updated_at is left alone: it is not activity.
UPDATE orders
SET
    draft_email_sent_at = unixepoch(),
    email_failures = 0
WHERE
    id = @id
    AND status = 'DRAFT'
    AND draft_email_sent_at IS NULL
    AND email_failures < @max_email_attempts
    AND (payment_pending_at IS NULL OR payment_pending_at <= CAST(@payment_pending_before AS INTEGER))
    AND updated_at <= @idle_before;

-- name: UndoDraftEmailSent :exec
-- The draft email failed to send: the draft can be emailed again.
UPDATE orders
SET draft_email_sent_at = NULL
WHERE id = @id;

-- name: GiveUpEmail :exec
-- The reminder's last attempt failed: the scans skip the order from now on.
UPDATE orders
SET email_failures = @max_email_attempts
WHERE id = @id;

-- name: ListOrdersNeedingReminder :many
-- Owing orders, a reminder interval after submit or the last reminder, while their reminder was not given up.
SELECT o.id
FROM orders o
JOIN order_totals t ON t.order_id = o.id
WHERE
    o.status IN ('PENDING', 'PARTIALLY_PAID')
    AND (o.payment_pending_at IS NULL OR o.payment_pending_at <= CAST(@payment_pending_before AS INTEGER))
    AND o.reminder_count < @max_reminders
    AND o.email_failures < @max_email_attempts
    AND COALESCE(o.last_reminder_at, o.updated_at) <= CAST(@reminded_before AS INTEGER)
    AND t.total_amount_cents > t.amount_paid_cents
ORDER BY COALESCE(o.last_reminder_at, o.updated_at), o.id
LIMIT @max_fetch;

-- name: GetOrderNeedingReminder :one
-- One order of ListOrdersNeedingReminder, if it still needs the reminder.
SELECT
    o.currency_code,
    o.last_reminder_at,
    s.email,
    s.first_name,
    CAST(t.total_amount_cents - t.amount_paid_cents AS INTEGER) AS balance_cents
FROM orders o
JOIN order_totals t ON t.order_id = o.id
JOIN submissions s ON s.id = o.submission_id
WHERE
    o.id = @id
    AND o.status IN ('PENDING', 'PARTIALLY_PAID')
    AND (o.payment_pending_at IS NULL OR o.payment_pending_at <= CAST(@payment_pending_before AS INTEGER))
    AND o.reminder_count < @max_reminders
    AND COALESCE(o.last_reminder_at, o.updated_at) <= CAST(@reminded_before AS INTEGER)
    AND t.total_amount_cents > t.amount_paid_cents;

-- name: MarkReminderSent :execrows
-- Counts the reminder before it is sent, re-checking ListOrdersNeedingReminder so a payment or another
-- job that landed meanwhile stops the email. updated_at is left alone: the reminder is not activity.
UPDATE orders
SET
    reminder_count = reminder_count + 1,
    last_reminder_at = unixepoch(),
    email_failures = 0
WHERE
    id = @id
    AND status IN ('PENDING', 'PARTIALLY_PAID')
    AND (payment_pending_at IS NULL OR payment_pending_at <= CAST(@payment_pending_before AS INTEGER))
    AND reminder_count < @max_reminders
    AND email_failures < @max_email_attempts
    AND COALESCE(last_reminder_at, updated_at) <= CAST(@reminded_before AS INTEGER)
    AND EXISTS (
        SELECT 1
        FROM order_totals t
        WHERE
            t.order_id = orders.id
            AND t.total_amount_cents > t.amount_paid_cents
    );

-- name: UndoReminderSent :exec
-- The reminder failed to send: restores the count and schedule it had before.
UPDATE orders
SET
    reminder_count = reminder_count - 1,
    last_reminder_at = @previous_reminder_at
WHERE id = @id;
