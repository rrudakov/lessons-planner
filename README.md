# Lessons planner for private teachers

The app should help teachers to manage their lessons, schedule,
students, payments.  Teacher here is a person who gives personal
lessons or lessons for small groups of students, not a common school
teacher, but a small private business owner.  The app can be also used
by students or student's parents to view the schedule, feedback for
lessons, prices for lessons, attached pictures.  Parents/students
should also be able to cancel a lesson if they cannot attend it, if
the lesson is canceled too late, the payment still should be charged.

See the [design document](./docs/design.md)

## Status

A learning project in progress, written by hand in Go. AI tools are
used only for review (see [AGENTS.md](./AGENTS.md)).

## Tech stack

Go stdlib net/http, PostgreSQL with pgx/sqlc/goose, templ + HTMX,
slog, golangci-lint.
