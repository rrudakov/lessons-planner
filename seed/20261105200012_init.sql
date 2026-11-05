-- +goose Up
WITH test_spaces AS (
INSERT INTO spaces (display_name, time_zone)
  VALUES
    ('Burzum', 'Europe/Amsterdam')
  RETURNING
    *)
  INSERT INTO students (space_id, first_name, last_name)
  SELECT
    s.id,
    n.first_name,
    n.last_name
  FROM
    test_spaces AS s
    CROSS JOIN (
      VALUES ('John', 'Doe'),
        ('Jane', 'Doe')) AS n (first_name, last_name);
