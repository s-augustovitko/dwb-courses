-- name: GetRegistrationByKey :one
SELECT
    o.id AS order_id,
    o.status,
    o.submission_id,
    o.payment_pending_at,
    s.email
FROM submissions s
JOIN orders o ON o.submission_id = s.id
WHERE
    s.form_id = ?
    AND s.id_type_id = ?
    AND s.document_number = ?
    AND s.cancelled_at IS NULL
LIMIT 1;

-- name: CreateDraftOrder :one
INSERT INTO orders (
    id,
    submission_id,
    currency_code,
    status,
    access_token_hash
) VALUES (
    ?, ?, ?, 'DRAFT', ?
)
RETURNING *;

-- name: GetOrderByTokenHash :one
SELECT
    o.*,
    t.total_amount_cents,
    t.amount_paid_cents
FROM orders o
JOIN order_totals t ON t.order_id = o.id
WHERE o.access_token_hash = ?
LIMIT 1;

-- name: CountUnselectedActiveSessions :one
-- Active sessions of the form that the submission did not select (0 means every open session is selected).
SELECT COUNT(*) AS count
FROM sessions s
WHERE
    s.form_id = ?
    AND s.is_active = TRUE
    AND s.id NOT IN (
        SELECT session_id
        FROM submission_sessions
        WHERE submission_id = ?
    );

-- name: SetOrderPending :exec
UPDATE orders
SET
    status = 'PENDING',
    updated_at = unixepoch()
WHERE
    id = ?
    AND status = 'DRAFT';

-- name: SetSubmissionDietaryPreference :exec
UPDATE submissions
SET
    dietary_preference = ?,
    updated_at = unixepoch()
WHERE id = ?;

-- name: UpdateDraftOrderCurrency :exec
UPDATE orders
SET
    currency_code = ?,
    updated_at = unixepoch()
WHERE
    id = ?
    AND status = 'DRAFT';

-- name: ClearSubmissionSessions :exec
DELETE FROM submission_sessions
WHERE submission_id = ?;

-- name: ClearSubmissionMeals :exec
DELETE FROM submission_meals
WHERE submission_id = ?;

-- name: ClearOrderSessionItems :exec
DELETE FROM order_session_items
WHERE order_id = ?;

-- name: ClearOrderMealItems :exec
DELETE FROM order_meal_items
WHERE order_id = ?;

-- name: ClearOrderDiscountItems :exec
DELETE FROM order_discount_items
WHERE order_id = ?;

-- name: ClearOrderDonationItem :exec
DELETE FROM order_donation_items
WHERE order_id = ?;

-- name: DeleteDraftOrder :execrows
-- Only deletes a DRAFT idle since idle_before with no payment, recorded or in flight.
DELETE FROM orders
WHERE
    orders.id = @id
    AND status = 'DRAFT'
    AND (payment_pending_at IS NULL OR payment_pending_at <= CAST(@payment_pending_before AS INTEGER))
    AND updated_at <= @idle_before
    AND NOT EXISTS (SELECT 1 FROM payments p WHERE p.order_id = orders.id);

-- name: SetPaymentPending :exec
-- No updated_at: the payment flow already calls TouchOrder.
UPDATE orders
SET payment_pending_at = unixepoch()
WHERE id = @id;

-- name: ClearPaymentPending :exec
-- No updated_at: the payment flow already calls TouchOrder or SetOrderStatus.
UPDATE orders
SET payment_pending_at = NULL
WHERE id = ?;

-- name: TouchOrder :exec
-- Marks the order as active now (a payment attempt starts), which keeps the draft cleanup away from it.
UPDATE orders
SET updated_at = unixepoch()
WHERE id = ?;

-- name: ListExpiredDrafts :many
-- Drafts emailed before emailed_before, or given up and idle since given_up_before.
SELECT
    o.id,
    o.submission_id,
    o.payment_pending_at
FROM orders o
WHERE
    o.status = 'DRAFT'
    AND (
        o.draft_email_sent_at <= CAST(@emailed_before AS INTEGER)
        OR (o.email_failures >= @max_email_attempts AND o.updated_at <= @given_up_before)
    )
    AND (o.payment_pending_at IS NULL OR o.payment_pending_at <= CAST(@payment_pending_before AS INTEGER))
    AND o.updated_at <= @idle_before
ORDER BY o.updated_at, o.id
LIMIT @max_fetch;

-- name: GetOrderToken :one
SELECT
    access_token_hash,
    token_version,
    status
FROM orders
WHERE id = ?;

-- name: SetOrderTokenVersion :execrows
-- Moves the order to a new derived token, unless another writer already did
-- or the order was cancelled.
UPDATE orders
SET
    token_version = @new_version,
    access_token_hash = @access_token_hash
WHERE
    id = @id
    AND token_version = @old_version
    AND status != 'CANCELLED';

-- name: CancelSubmission :exec
UPDATE submissions
SET
    cancelled_at = unixepoch(),
    updated_at = unixepoch()
WHERE id = @id;

-- name: ClearOrderTokenHash :exec
UPDATE orders
SET
    access_token_hash = NULL,
    updated_at = unixepoch()
WHERE id = ?;

-- name: ListOrderDiscountLines :many
-- Discount lines of an order with the catalog type, to tell automatic from manual discounts.
SELECT
    odi.id,
    odi.discount_id,
    odi.name_snapshot,
    odi.amount_cents,
    d.discount_type,
    d.hint_text,
    d.cutoff_date
FROM order_discount_items odi
JOIN discounts d ON d.id = odi.discount_id
WHERE odi.order_id = ?
ORDER BY odi.created_at, odi.id;

-- name: ListRegistrations :many
-- Staff list; statuses is comma-separated; search_words is a JSON array of words, each a substring
-- of search_text, normalized like it.
SELECT
    o.id AS order_id,
    o.status,
    o.currency_code,
    o.created_at,
    s.form_id,
    f.title AS form_title,
    s.first_name,
    s.last_name,
    s.document_number,
    s.email,
    t.total_amount_cents,
    t.amount_paid_cents
FROM orders o
JOIN order_totals t ON t.order_id = o.id
JOIN submissions s ON s.id = o.submission_id
JOIN forms f ON f.id = s.form_id
WHERE
    (CAST(sqlc.narg('form_id') AS BLOB) IS NULL OR s.form_id = sqlc.narg('form_id'))
    AND (
        (CAST(sqlc.narg('statuses') AS TEXT) IS NULL AND o.status != 'DRAFT')
        OR instr(',' || sqlc.narg('statuses') || ',', ',' || o.status || ',') > 0
    )
    AND NOT EXISTS (
        SELECT 1
        FROM json_each(CAST(sqlc.narg('search_words') AS TEXT)) w
        WHERE instr(s.search_text, w.value) = 0
    )
ORDER BY o.created_at DESC, o.id DESC
LIMIT @page_limit OFFSET @page_offset;

-- name: ExportRegistrations :many
-- Staff CSV export; same filters as ListRegistrations, without pagination.
SELECT
    o.status,
    o.currency_code,
    o.created_at,
    f.title AS form_title,
    s.first_name,
    s.last_name,
    it.label AS id_type_label,
    s.document_number,
    t.total_amount_cents,
    t.amount_paid_cents,
    CAST(COALESCE((
        SELECT GROUP_CONCAT(DISTINCT p.method)
        FROM payments p
        WHERE p.order_id = o.id
    ), '') AS TEXT) AS payment_methods
FROM orders o
JOIN order_totals t ON t.order_id = o.id
JOIN submissions s ON s.id = o.submission_id
JOIN forms f ON f.id = s.form_id
JOIN id_types it ON it.id = s.id_type_id
WHERE
    (CAST(sqlc.narg('form_id') AS BLOB) IS NULL OR s.form_id = sqlc.narg('form_id'))
    AND (
        (CAST(sqlc.narg('statuses') AS TEXT) IS NULL AND o.status != 'DRAFT')
        OR instr(',' || sqlc.narg('statuses') || ',', ',' || o.status || ',') > 0
    )
    AND NOT EXISTS (
        SELECT 1
        FROM json_each(CAST(sqlc.narg('search_words') AS TEXT)) w
        WHERE instr(s.search_text, w.value) = 0
    )
ORDER BY o.created_at DESC, o.id DESC;
