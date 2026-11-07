-- name: ListSpaces :many
SELECT
  *
FROM
  spaces
ORDER BY
  id DESC;

-- name: CreateSpace :one
INSERT INTO spaces (display_name, time_zone)
  VALUES ($1, $2)
RETURNING
  *;

-- name: GetSpace :one
SELECT
  *
FROM
  spaces
WHERE
  id = $1;

-- name: GetOldestSpace :one
SELECT
  *
FROM
  spaces
ORDER BY
  id
LIMIT 1;
