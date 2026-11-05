# Design document for lessons planner application

Lessons planner is a working name, the app name and the domain name
should be interesting and memorable.  A good name will be chosen
later.

## High-level overview

The app should help teachers to manage their lessons, schedule,
students, payments.  Teacher here is a person who gives personal
lessons or lessons for small groups of students, not a common school
teacher, but a small private business owner.  The app can be also used
by students or student's parents to view the schedule, feedback for
lessons, prices for lessons, attached pictures.  Parents/students
should also be able to cancel a lesson if they cannot attend it, if
the lesson is canceled too late, the payment still should be charged.

## Core entities

### Actors

- Account: a user who can login, a teacher or a student/parent.  Since
  parent can have more than one kid, a single account can be used to
  manage more than one student.  Students are linked to an account.
- Teacher: a business owner, an admin of their space.  Can add new
  students, lessons, set prices, modify schedule, attach pictures and
  feedback to individual lessons.
- Student: who takes lessons.  Can see the schedule, prices, read the
  feedback.  Can cancel upcoming lessons.  Cannot see other student's
  data.

### Glossary

- Teacher: a user with teacher role, primary user of the system in the
  phase 1.
- Lesson: an activity that occurs weekly and involves one or more
  students.  If more than one student is involved it's a group lesson.
- Occurrence: one instance of a lesson, can be moved or canceled by
  the teacher.
- Attendance: a visit of a single occurrence by a single student.  Has
  price, can be canceled (in time or too late), missed or attended.
  Attendances also used to represent charges (see [payments
  model](#payments-model) section).
- Enrollment: assignment of a single student to a single lesson.  Has
  price, enrollment start and optional end date.
- Student: someone who attends lessons in the teacher's space.
- Space: an isolated container that isolates lessons and all resources
  linked with them.  Teachers can belong to multiple spaces.
- Expense: teacher has expenses, such as rent, or some materials
  required for the lessons.  Teacher can optionally register expenses.
  This money will be subtracted from the sum of all received payments
  to calculate total profit.

Payments terms are listed in the [payments model](#payments-model)
section.


### DB tables

Every table has `created_at` and `updated_at` columns with type
timestamptz and default `now()`.  `updated_at` is set to a current
timestamp on every UPDATE in the Go code.

#### spaces

Columns:
- `id` bigint GENERATED ALWAYS AS IDENTITY.
- `display_name` text. Short name of the organization/business.
- `time_zone` text, must be a valid IANA time zone name
  (e.g. "Europe/Amsterdam").  Validated in Go code.

#### users

Columns:
- `id` bigint GENERATED ALWAYS AS IDENTITY.
- `email` text, email used to login to the system.
- `password_hash` text, password hash used for password verification.
- `first_name` text, optional.
- `last_name` text, optional.

Unique constraint on `email`.

#### users_memberships

Holds links of users with spaces and roles.

Columns:
- `user_id` bigint, reference to users (id).
- `space_id` bigint, reference to spaces (id).
- `role` text, user's role. Either `teacher` or `parent`.

Unique constraint on `user_id` + `space_id` is a primary key.

Check constraint `role` in (`teacher`, `parent`).

#### lessons

Columns:
- `id` bigint GENERATED ALWAYS AS IDENTITY.
- `space_id` bigint, reference to spaces (id).
- `day` text, day of week on which the lesson occurs.
- `time` time, time of day when the lesson occurs.
- `start_date` date, day of the first occurrence of the lesson.
- `duration` integer, duration of the lesson in minutes.
- `end_date` date, nullable.  The day of the last occurrence of
  the lesson.

Check constraint `day` in (`monday`, `tuesday`, `wednesday`,
`thursday`, `friday`, `saturday`, `sunday`).

Unique constraint on `id` + `space_id`.

Display name is out of scope for the phase 1.

#### lessons_occurrences

Columns:
- `id` bigint GENERATED ALWAYS AS IDENTITY.
- `lesson_id` bigint, reference to lessons (id).
- `scheduled_at` timestamptz, timestamp of the lesson
  according to the lessons schedule.  Immutable.
- `starts_at` timestamptz, timestamp of actual lesson's
  occurrence.  Can be changed by the teacher if the lesson was
  rescheduled to another day/time.
- `duration` integer, optional. An actual duration of the lesson in
  minutes.  If null, equals to the original lesson's duration.
- `is_canceled` boolean, default `false`.  If teacher cancels the
  entire lesson occurrence, set to `true`.

Unique constraint on `lesson_id` + `scheduled_at`.

#### students

Columns:
- `id` bigint GENERATED ALWAYS AS IDENTITY.
- `space_id` bigint, reference to spaces (id).
- `first_name` text.
- `last_name` text.

Unique constraint on `id` + `space_id`.

#### users_students

Holds many to many relations between students and users.

Columns:
- `user_id` bigint, reference to users (id).
- `student_id` bigint, reference to students (id).

Unique constraint `user_id` + `student_id` is a primary key.

#### students_lessons

Holds the student's assignments to the lessons.

Columns:
- `student_id` bigint, reference to students (id).
- `lesson_id` bigint, reference to lessons (id).
- `space_id` bigint, reference to spaces (id).
- `price` bigint, price of the lesson in cents.
- `enrolled_from` date, when the student starts attending the
  lesson.
- `enrolled_until` date, optional, when the student stops
  attending the lessons.

Unique constraint `student_id` + `lesson_id` is a primary key.

Check constraint `enrolled_until` >= `enrolled_from`.

Multi-column foreign key (`student_id`, `space_id`) reference to
students (`id`, `space_id`).

Multi-column foreign key (`lesson_id`, `space_id`) reference to
lessons (`id`, `space_id`).

#### attendances

Holds the student's attendances of the lessons.

Columns:
- `student_id` bigint, reference to students (id).
- `occurrence_id` bigint, reference to lessons_occurrences (id).
- `price` bigint, price in cents stored as integer.
- `status` text, status of the attendance, see below for values.
- `canceled_at` timestamptz, optional.  Timestamp when user canceled the
  attendance.  Kept for the record.

Unique constraint `student_id` + `occurrence_id` is a primary key.

Check constraint: `status` in (`attended`, `missed`, `canceled`,
`canceled_with_fine`).

`status` is a plain text and not enum because it's easier to extend if
we need more statuses later.  Possible values are:
- `attended` - must be set by the teacher after the lesson.
- `missed` - student didn't show up on the lesson without a
  notification.
- `canceled` - student canceled the lesson in time (free of charge).
- `canceled_with_fine` - student canceled the lesson too late (fine is
  applied).

#### payment_requests

Holds the requests for payments.

Columns:
- `id` bigint GENERATED ALWAYS AS IDENTITY.
- `student_id` bigint, reference to students (id).  Student, the
  payer.
- `amount` bigint, amount snapshot in cents.
- `sent_on` date, the date when the request was sent.
- `closed_on` date, nullable.  The date when the request was closed.

Unique constraint: `id` + `student_id`.

If payment request wasn't paid or the amount should be changed, the
request can be deleted until it has a linked payment.  If request has
a linked payment, close it and send a new one.

#### payments

Holds the payments received by teacher.

Columns:
- `id` bigint GENERATED ALWAYS AS IDENTITY.
- `student_id` bigint, reference to students (id).  The payer.
- `request_id` bigint, reference to payment_requests (id).  Optional
  payment request that is linked to the payment.
- `amount` bigint, amount of the payment in cents.
- `paid_on` date.  When the money was received.

Multi-column foreign key (request_id, student_id) reference to
payment_requests (id, student_id) with MATCH SIMPLE.

When teacher receives money, they register it as a payment, optionally
linking it with a corresponding payment request.  The amounts of all
payments linked to a request are summed.  The request is considered as
paid when the amount of all payments is equal or larger than the
request amount.  The request status is a computed value.  Any surplus
shows up as credit in the balance.

#### expenses

Holds the teacher's expenses.

Columns:
- `id` bigint GENERATED ALWAYS AS IDENTITY.
- `space_id` bigint, reference to space (id).
- `display_name` text, short description of the expense.
- `amount` bigint, amount of the expense in cents.
- `spent_on` date, when the expense occurred.

## Payments model

### Terms

- **Charge**: the amount a student owes for one attendance.  Statuses
  attended, missed and canceled_with_fine produce a charge equal to
  the attendance's price. canceled, and occurrences canceled by the
  teacher, produce none. Charges aren't stored; they're derived from
  attendances.
- **Payment**: money a student actually paid, with an amount and the
  date received. It's a fact, independent of any request.
- **Balance (per student)**: all their payments minus all their
  charges.
  - Negative balance = debt: they owe money.
  - Positive balance = credit: they've paid ahead. This covers both
    prepaid parents and overpayments.
  - Zero = settled.
- **Payment request**: a record that the teacher asked a student for a
  specific amount on a specific date. It never changes the balance.
- **Request status (computed from the linked payments)**: unpaid
  (nothing linked), paid partially (less than the amount), paid (at
  least the amount), and closed (the teacher stopped expecting more
  money).
- **Income (per period)**: all payments received in that period, by
  received date.
- **Expected income (per period)**: all charges for that period's
  lessons. This includes computed future occurrences, so it's a
  forecast rather than money.  For future occurrences: every enrolled
  student attends at the enrollment price; teacher-canceled
  occurrences and on-time cancellations are excluded.
- **Profit (per period)**: income minus expenses.

### Rules

Attendance produces a _Charge_ if its status is one of the following:
- `attended`
- `missed`
- `canceled_with_fine`

A charge is produced only for occurrences that are not canceled by the
teacher.

The balance per student is calculated as:

```
sum(payments) - sum(charges)
```

The balance as of date D counts payments with `paid_on` ≤ D, and
charges whose occurrence's `starts_at` is on or before D (dates are in
the space's time zone).

If balance is zero, it means all the charges are settled and nobody
owes anything to anyone.  A positive balance means student paid more
than was charged in total, so it can cover future lessons.  A negative
balance means student still owes the teacher money.

Payment requests are only required to track down what was sent to
students and doesn't affect the balance.  A payment request can have
one of the following computed statuses:
- `unpaid` - no linked payments.
- `paid_partially` - the total amount of the linked payments is less
  than requested amount.
- `paid` - the total amount of the linked payments is equal or larger
  than the requested amount.
- `closed` - `closed_on` is non-null with `unpaid` or `paid_partially`
  conditions.

If request is unpaid or paid partially, teacher can close it manually,
in this case the `closed_on` is set to the current date.

### Example

|Date    |Event                        |Charges|Payments|Balance|Request           |
|:-------|:----------------------------|:------|:-------|:------|:-----------------|
|Oct 1-29|4 lessons attended           |€80    |-       |-€80   |-                 |
|Oct 31  |request sent for €80         |       |        |-€80   |unpaid            |
|Nov 3   |parent pays €50              |       |€50     |-€30   |paid partially    |
|Nov 5   |Nov 5 lesson canceled on time|€0     |        |-€30   |paid partially    |
|Nov 10  |parent pays €50              |       |€50     |+€20   |paid (€100 >= €80)|
|Nov 30  |3 November lessons attended  |€60    |        |-€40   |                  |

## Use cases (phase 2)

### Register a student

- Student/parent signs up in the system in a teacher's space via an
  invitation link from the teacher.
- Teacher creates lessons for the student
- Student can see the schedule and prices.

### Attend a lesson

- Student attends the lesson according to schedule
- Teacher marks student as present on the lesson
- Teacher can optionally add a feedback and pictures to the lesson for
  the student.
- Student can see the feedback and pictures.

### Cancel a lesson

- Student cannot attend the lesson and cancels it more than 24 hours
  in advance.  Attendance `status` is set to `canceled`.
- Teacher gets a notification and can optionally create a lesson for
  another student at this time.
- Student who skipped the lesson is not charged for the lesson.

**NOTE**: In phase 1 teacher cancels a lesson on behalf of the
  student.  Teacher picks an appropriate status based on the
  notification time.

### Cancel a lesson with fine

- Student cannot attend the lesson and cancels it less than 24 hours
  in advance.  Attendance `status` is set to `canceled_with_fine`.
- Teacher gets a notification and can optionally create a lesson for
  another student at this time.
- Student who skipped the lesson is charged the full price.

**NOTE**: In phase 1 teacher cancels a lesson on behalf of the
  student.  Teacher picks an appropriate status based on the
  notification time.

### Lesson is missed without a notification

- Student skipped a lesson without any actions in the system.
- Teacher marks attendance as `missed`.
- Student who skipped the lesson is charged the full price.

### Lesson is canceled by the teacher

- Teacher cannot give the lesson and cancels it.  Lesson occurrence
  `is_canceled` is set to `true`.
- Student(s) receive an email notification.
- Student(s) are not charged for the lesson.

### Reminders

- Before the lesson, students get automatic email notifications.

## Scale

The initial scale is a single teacher and at most 50 students.  Later
we might offer the service to other teachers if there is interest, but
I do not expect the app to be used by thousands of users.

Multi-tenancy should be part of the initial implementation.  Even for
a single teacher we should create their own space.

## MVP

The initial version should at least replace a current bookkeeping the
teacher has in Excel spreadsheet.  The schedule, students, prices,
total expected income, total profit.

### Entities for the phase 1

- `spaces`
- `users`
- `users_memberships`
- `lessons`
- `lessons_occurrences`
- `students`
- `students_lessons`
- `attendances`
- `payment_requests`
- `payments`
- `expenses`

Out of scope:
- automatic payments via Mollie.
- email notifications.
- feedback and attachments for student's attendances.
- parents sign up.

### Use cases for the phase 1

#### Teacher signup

In the phase 1 space name is a part of signup.  We will create a
separate space for every new registered teacher.

1. User opens signup form.  Form has email, password, space name inputs.
2. User fills in and submits the form.
3. New user is created.
4. A new space is created.
5. A new user membership is created, the role is set to `teacher`.
6. All 3 database inserts happened in a single transaction.

#### Login

1. User opens login form.  Form has email and password fields.
2. User fills in the form and submits.
3. User is logged in.

#### Logout

1. User is logged in.
2. User clicks logout button.
3. User is logged out and can only see signup or login pages.

#### Add a student

1. Teacher is logged in.
2. Teacher opens form to add a student.  Form has first name and last
   name fields.
3. Teacher fills in and submits the form.
4. A new student is created and added to the teacher's space.

#### Create a lesson series

1. Teacher is logged in.
2. Teacher opens form to add a lesson. Form has day, time, start-date,
   duration and optional end-date fields.
3. Teacher fills in and submits the form.
4. A new lesson is created in the teacher's space.

#### Enroll a student in a lesson

1. Teacher is logged in.
2. Teacher opens an existing lesson and clicks add student button.
3. Teacher picks a student from the list.
4. A new form to enroll the selected student in the lesson is open.
   The form has price, start date and optional end date.
5. Teacher fills in and submits the form.
6. The student is linked with the lesson now and a new
   students_lessons entry is created.

#### See the week's schedule

1. Teacher is logged in.
2. Teacher opens the schedule page.
3. The schedule has all past and future lesson occurrences of the
   selected week presented as an agenda.
4. If occurrence is missing in the database it's computed on the
   server and has only default lesson's information.
5. If occurrence exists in the database, it may include optional
   information, such as the actual start time, duration or status.  A
   computed occurrence and a stored one with the same `scheduled_at`
   are the _same occurrence_, the stored row replaces the computed
   one.
6. Every occurrence has a list of students enrolled on that
   occurrence's date.
7. Every student has an attendance status if attendance exists in the
   database.
8. Include stored occurrences whose `starts_at` is in the week,
   compute occurrences whose `scheduled_at` is in the week, merge by
   `scheduled_at`, then display by `starts_at`.

#### Cancel a single occurrence

1. Teacher is logged in.
2. Teacher opens the schedule page.
3. Teacher finds a lesson occurrence and clicks cancel button.
4. Occurrence `is_canceled` is set to `true` in the database (if
   occurrence doesn't exist in the database a new entry is created).

#### Move a single occurrence

1. Teacher is logged in.
2. Teacher opens the schedule page.
3. Teacher finds a lesson occurrence and clicks edit button.
4. Teacher sets a new date, time and duration and submits the form.
5. Occurrence `starts_at` and `duration` is updated in the database
   (if occurrence doesn't exist in the database a new entry is
   created).
6. Occurrence is displayed in the agenda considering the new start
   time and duration.
7. Next and previous occurrences are not affected and displayed on the
   old places.

#### Mark attendance

1. Teacher is logged in.
2. Teacher opens the schedule page.
3. Teacher finds a lesson occurrence, occurrence has a list of
   students displayed.
4. Teacher clicks edit for each student, changes attendance status and
   clicks save.
5. A new attendance entry is created, it has status, selected by the
   teacher and price copied from the student's lesson.  If an
   attendance already exists it should be updated, but price stays
   unchanged.

#### Payment with request

1. Teacher sends a payment request to the client outside of the
   platform.
2. Teacher registers a new payment request.
3. Teacher receives money from the client.
4. Teacher registers a new payment and links it with the request.
5. Optionally teacher registers more payments for the same request.
6. System considers the request as paid if linked payments cover the
   amount, otherwise the request is considered as paid partially.
7. Payment is considered in total income.

#### Payment without request

1. Teacher receives a payment from the client.
2. Teacher registers the payment.
3. Payment is considered in total income.

#### Monthly overview per student

1. Teacher is logged in.
2. Teacher opens the student's list page.
3. Teacher finds a student and clicks on it.
4. The page has the monthly overview of the student:
   - month's charges, computed from the attendances.
   - month's payments, computed from the payments.
   - end balance - balance carried over + total month's payments - total
     month's charges.
   - balance carried over - a positive or negative balance from the
     previous month(s).
   - payment requests sent this month or still open and their statuses.

#### Monthly totals

1. Teacher is logged in.
2. Teacher opens a month overview page (possibly a home page).
3. The page has total monthly overview:
   - total income amount
   - total expenses amount
   - expenses overview - a list of expenses, amounts and names.
   - total profit
   - expected income at the end of the month

#### Register an expense

1. Teacher is logged in.
2. Teacher opens a month overview page.
3. Teacher clicks the "Register expense" button.
4. Register expense form is open.  Form includes display name, amount
   and optional date (pre-filled with the current date) fields.
5. Teacher fills in the form and submits.
6. A new expense is registered and listed in the monthly overview
   among other expenses.

### Roadmap

- [x] Finish health check API.
- [x] Middleware: request logging, panic recovery, request IDs.
- [ ] First slice, add a student + list of students.  This includes
      migrations + seed data, also the "current space" middleware that
      inserts the seeded space.
- [ ] templ components and HTMX for interactivity.
- [ ] Lessons and enrollment: create a series, enroll a student.
- [ ] Week schedule: computed occurrences and the merge rule.
- [ ] Cancel/move occurrence, mark attendance.
- [ ] Payments: payment requests, payments, then per-student monthly
      overview (balance as of date).
- [ ] Expenses and monthly totals.
- [ ] Auth: signup in one transaction, login/logout, sessions, replace
      the "current space" middleware, security.
- [ ] Testing: integration tests with testcontainers against a real
      Postgres.

## Decision log

- a single lesson's schedule cannot be described as more than once per
  week.  Lessons repeat weekly only; biweekly or monthly schedules are
  not supported in phase 1.  This is a deliberate choice, if a single
  student has more than once lesson per week, multiple lesson records
  must be created.  This also adds flexibility: on Monday student can
  have a private lesson that lasts 2 hours and charged 40 euro per
  hour (80 euro per lesson), on Wednesday the same student attends a
  group lesson that lasts 1 hour and charged 15 euro per hour (15 euro
  per lesson).  This cannot be described as a single rule.
- student cannot re-join the same lesson after leaving.  The unique
  constraint prevents it.  This is a trade-off to use a simple PK over
  an exclusion constraint.  If student has to leave in May and re-join
  in September, a new lesson should be created.  If student wants to
  re-join a group lesson, the end date must be set for the old group
  lesson and the new one should be created.
- all amounts are stored in the database as bigint and represent total
  cents.
- Timestamps are stored in the database in UTC time zone and converted
  to a local date time in Go using `spaces.time_zone`.
- PostgreSQL enums should not be used.  Instead use text with check
  constraint.
- Lessons occurrences are not stored ahead of time.  Future
  occurrences are calculated in Go.  Occurrence is saved to the
  database only when some metadata is being changed for it
  (e.g. attendance).
- To ensure data integrity we use composite foreign keys.
- Payment request status is computed in SQL based on the sum of
  amounts of all linked payments.
- Money is represented as a ledger described in
  [payments](#payments-model) section.
- `updated_at` is set in Go code.
- features first; auth deferred behind a context-based current-space
  seam, so handlers don't change when sessions arrive.
- seed data is dev-only, separate from migrations, no hard-coded ids,
  a one-command reset.
