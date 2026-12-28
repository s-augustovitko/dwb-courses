-- name: CreateSubmission :one
INSERT INTO submissions (
    id,
    form_id,
    first_name,
    last_name,
    document_number,
    id_type_id,
    country_code,
    phone_number,
    email,
    arrival_date,
    departure_date,
    insurance_provider,
    insurance_policy_number,
    emergency_contact_name,
    emergency_contact_phone,
    emergency_contact_country_code,
    emergency_contact_email,
    audience,
    dietary_preference,
    search_text
) VALUES (
    ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
)
RETURNING *;

-- name: GetSubmissionById :one
SELECT *
FROM submissions
WHERE id = ?
LIMIT 1;

-- name: UpdateSubmission :exec
UPDATE submissions
SET
    first_name = ?,
    last_name = ?,
    document_number = ?,
    id_type_id = ?,
    country_code = ?,
    phone_number = ?,
    email = ?,
    arrival_date = ?,
    departure_date = ?,
    insurance_provider = ?,
    insurance_policy_number = ?,
    emergency_contact_name = ?,
    emergency_contact_phone = ?,
    emergency_contact_country_code = ?,
    emergency_contact_email = ?,
    search_text = ?,
    updated_at = unixepoch()
WHERE id = ?;

-- name: DeleteSubmission :exec
DELETE FROM submissions
WHERE id = ?;

-- name: AddSubmissionSession :exec
INSERT INTO submission_sessions (
    submission_id,
    session_id
) VALUES (
    ?, ?
);

-- name: LinkAllActiveSessionsToSubmission :exec
-- For forms with disable_session_selection: links every active session priced in the currency.
INSERT INTO submission_sessions (
    submission_id,
    session_id
)
SELECT
    @submission_id,
    s.id
FROM sessions s
JOIN session_prices sp ON sp.session_id = s.id AND sp.currency_code = @currency_code
WHERE
    s.form_id = @form_id
    AND s.is_active = TRUE;

-- name: RemoveSubmissionSession :exec
DELETE FROM submission_sessions
WHERE
    submission_id = ?
    AND session_id = ?;

-- name: CountSubmissionSessions :one
SELECT COUNT(*) AS count
FROM submission_sessions
WHERE submission_id = ?;

-- name: ListSubmissionSessionIds :many
SELECT session_id
FROM submission_sessions
WHERE submission_id = ?
ORDER BY session_id;

-- name: AddSubmissionMeal :exec
INSERT INTO submission_meals (
    submission_id,
    meal_id
) VALUES (
    ?, ?
);

-- name: LinkAllActiveMealsToSubmission :exec
-- For forms with disable_meal_selection: links every active meal priced in the currency.
INSERT INTO submission_meals (
    submission_id,
    meal_id
)
SELECT
    @submission_id,
    m.id
FROM meals m
JOIN meal_prices mp ON mp.meal_id = m.id AND mp.currency_code = @currency_code
WHERE
    m.form_id = @form_id
    AND m.is_active = TRUE;

-- name: RemoveSubmissionMeal :exec
DELETE FROM submission_meals
WHERE
    submission_id = ?
    AND meal_id = ?;

-- name: CountSubmissionMeals :one
SELECT COUNT(*) AS count
FROM submission_meals
WHERE submission_id = ?;

-- name: ListSubmissionMealIds :many
SELECT meal_id
FROM submission_meals
WHERE submission_id = ?
ORDER BY meal_id;
