-- name: ListStudents :many
SELECT
  *
FROM
  students
WHERE
  space_id = $1
ORDER BY
  first_name,
  last_name,
  id;

-- name: CreateStudent :one
INSERT INTO students (space_id, first_name, last_name)
  VALUES ($1, $2, $3)
RETURNING
  *;

-- name: GetStudent :one
SELECT
  *
FROM
  students
WHERE
  space_id = $1
  AND id = $2;
