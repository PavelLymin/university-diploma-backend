# Database documentation

## Scope

The database is designed for the diploma application's simplified scope: one customer organization, its subdivisions, system administrators, subdivision managers, and workers. A user has one role. Manager access to subdivisions is stored through `manager_subdivisions`.

All timestamps use PostgreSQL `timestamptz`. UUID primary keys are generated with `gen_random_uuid()`. In the tables below, `Nullable = YES` means the column may be `NULL`.

## Tables

| Name | Columns | Comment |
|---|---:|---|
| `users` | 8 | User accounts, roles, and account status |
| `employees` | 16 | Worker profile, questionnaire, and review result |
| `subdivisions` | 8 | Stores, distribution centers, and other work locations |
| `manager_subdivisions` | 3 | Manager access to subdivisions |
| `work_types` | 3 | Work type catalog |
| `jobs` | 12 | Shift requests created for a subdivision |
| `job_assignments` | 13 | Assignment of an employee to a job |
| `attendance_events` | 8 | Start and end marks made by QR or manually |
| `notifications` | 9 | In-app notifications for users |

### users

Stores accounts for administrators, managers, and workers. `role` is assigned by the system administrator and is not supplied by an unauthenticated client.

#### Columns

| Name | Type | Default | Nullable | Children | Parents | Comment |
|---|---|---|---|---|---|---|
| `id` | uuid | `gen_random_uuid()` | NO | `employees.user_id`, `employees.reviewed_by_user_id`, `manager_subdivisions.manager_id`, `jobs.created_by_user_id`, `job_assignments.assigned_by_user_id`, `job_assignments.finished_by_user_id`, `attendance_events.recorded_by_user_id`, `notifications.user_id` | — | Primary key |
| `phone` | text | — | NO | — | — | Login phone number; unique |
| `full_name` | text | — | NO | — | — | User's full name |
| `photo_url` | text | — | YES | — | — | Profile image URL |
| `status` | `user_status` | `ACTIVE` | NO | — | — | Account state |
| `role` | `user_role` | — | NO | — | — | `ADMIN`, `MANAGER`, or `WORKER` |
| `created_at` | timestamptz | `now()` | NO | — | — | Creation time |
| `updated_at` | timestamptz | `now()` | NO | — | — | Last update time |

#### Constraints

| Name | Type | Definition |
|---|---|---|
| `users_pkey` | PRIMARY KEY | `(id)` |
| `users_phone_key` | UNIQUE | `(phone)` |

#### Relations

| Parent | Child | Type |
|---|---|---|
| `users.id` | `employees.user_id` | One to zero-or-one |
| `users.id` | `employees.reviewed_by_user_id` | One to many; reviewer is optional |
| `users.id` | `manager_subdivisions.manager_id` | One to many |
| `users.id` | `jobs.created_by_user_id` | One to many |
| `users.id` | `job_assignments.assigned_by_user_id` | One to many; nullable for self-claims |
| `users.id` | `job_assignments.finished_by_user_id` | One to many; may be empty for automatic closure |
| `users.id` | `attendance_events.recorded_by_user_id` | One to many |
| `users.id` | `notifications.user_id` | One to many |

### employees

Stores the worker's profile and questionnaire. A worker can take shifts after the questionnaire has been approved.

#### Columns

| Name | Type | Default | Nullable | Children | Parents | Comment |
|---|---|---|---|---|---|---|
| `id` | uuid | `gen_random_uuid()` | NO | `job_assignments.employee_id` | — | Primary key |
| `user_id` | uuid | — | NO | — | `users.id` | Account owning this profile; unique |
| `birth_date` | date | — | NO | — | — | Date of birth |
| `residence_region` | text | — | NO | — | — | Region of residence |
| `registration_region` | text | — | YES | — | — | Registration address region |
| `registration_locality` | text | — | YES | — | — | Registration locality |
| `registration_street` | text | — | YES | — | — | Registration street |
| `registration_house` | text | — | YES | — | — | Registration house |
| `registration_apartment` | text | — | YES | — | — | Registration apartment |
| `inn` | text | — | NO | — | — | Taxpayer identification number |
| `status` | `employee_status` | `PENDING_REVIEW` | NO | — | — | Questionnaire review state |
| `reviewed_by_user_id` | uuid | — | YES | — | `users.id` | Administrator who reviewed the questionnaire |
| `reviewed_at` | timestamptz | — | YES | — | — | Review time |
| `rejection_reason` | text | — | YES | — | — | Reason for rejection |
| `created_at` | timestamptz | `now()` | NO | — | — | Creation time |
| `updated_at` | timestamptz | `now()` | NO | — | — | Last update time |

#### Constraints

| Name | Type | Definition |
|---|---|---|
| `employees_pkey` | PRIMARY KEY | `(id)` |
| `employees_user_id_key` | UNIQUE | `(user_id)` |
| `fk_employees_user_id_users` | FOREIGN KEY | `(user_id) → users(id)` |
| `fk_employees_reviewed_by_user_id_users` | FOREIGN KEY | `(reviewed_by_user_id) → users(id)` |

#### Relations

| Parent | Child | Type |
|---|---|---|
| `users.id` | `employees.user_id` | One to one |
| `users.id` | `employees.reviewed_by_user_id` | One to many, optional reviewer |

### subdivisions

Stores work locations belonging to the single organization in this diploma scope.

#### Columns

| Name | Type | Default | Nullable | Children | Parents | Comment |
|---|---|---|---|---|---|---|
| `id` | uuid | `gen_random_uuid()` | NO | `manager_subdivisions.subdivision_id`, `jobs.subdivision_id` | — | Primary key |
| `code` | text | — | NO | — | — | Internal location code; unique |
| `name` | text | — | NO | — | — | Subdivision name |
| `address` | text | — | NO | — | — | Location address |
| `contact_phone` | text | — | YES | — | — | Contact phone |
| `status` | `subdivision_status` | `ACTIVE` | NO | — | — | Whether the location is available in the system |
| `created_at` | timestamptz | `now()` | NO | — | — | Creation time |
| `updated_at` | timestamptz | `now()` | NO | — | — | Last update time |

#### Constraints

| Name | Type | Definition |
|---|---|---|
| `subdivisions_pkey` | PRIMARY KEY | `(id)` |
| `subdivisions_code_key` | UNIQUE | `(code)` |

#### Relations

| Parent | Child | Type |
|---|---|---|
| `subdivisions.id` | `manager_subdivisions.subdivision_id` | One to many |
| `subdivisions.id` | `jobs.subdivision_id` | One to many |

### manager_subdivisions

Associates managers with the subdivisions they can manage. The pair of identifiers is the primary key.

#### Columns

| Name | Type | Default | Nullable | Children | Parents | Comment |
|---|---|---|---|---|---|---|
| `manager_id` | uuid | — | NO | — | `users.id` | Must reference a user with role `MANAGER` |
| `subdivision_id` | uuid | — | NO | — | `subdivisions.id` | Managed subdivision |
| `created_at` | timestamptz | `now()` | NO | — | — | When access was granted |

#### Constraints

| Name | Type | Definition |
|---|---|---|
| `manager_subdivisions_pkey` | PRIMARY KEY | `(manager_id, subdivision_id)` |
| `fk_manager_subdivisions_manager_id_users` | FOREIGN KEY | `(manager_id) → users(id)` |
| `fk_manager_subdivisions_subdivision_id_subdivisions` | FOREIGN KEY | `(subdivision_id) → subdivisions(id)` |

#### Relations

| Parent | Child | Type |
|---|---|---|
| `users.id` | `manager_subdivisions.manager_id` | One to many |
| `subdivisions.id` | `manager_subdivisions.subdivision_id` | One to many |

### work_types

Catalog of work types that can be requested for a shift.

#### Columns

| Name | Type | Default | Nullable | Children | Parents | Comment |
|---|---|---|---|---|---|---|
| `id` | uuid | `gen_random_uuid()` | NO | `jobs.work_type_id` | — | Primary key |
| `name` | text | — | NO | — | — | Work type name; unique |
| `description` | text | — | YES | — | — | Description |

#### Constraints

| Name | Type | Definition |
|---|---|---|
| `work_types_pkey` | PRIMARY KEY | `(id)` |
| `work_types_name_key` | UNIQUE | `(name)` |

#### Relations

| Parent | Child | Type |
|---|---|---|
| `work_types.id` | `jobs.work_type_id` | One to many |

### jobs

Stores shift requests. A job belongs to one subdivision and one work type. It may require one or more employees.

#### Columns

| Name | Type | Default | Nullable | Children | Parents | Comment |
|---|---|---|---|---|---|---|
| `id` | uuid | `gen_random_uuid()` | NO | `job_assignments.job_id`, `notifications.job_id` | — | Primary key |
| `subdivision_id` | uuid | — | NO | — | `subdivisions.id` | Location where the work takes place |
| `work_type_id` | uuid | — | NO | — | `work_types.id` | Required work type |
| `created_by_user_id` | uuid | — | NO | — | `users.id` | Manager who created the job |
| `number` | text | Generated by backend | NO | — | — | Human-readable unique job number |
| `status` | `job_status` | `CREATED` | NO | — | — | Job state |
| `planned_start_at` | timestamptz | — | NO | — | — | Planned start |
| `planned_end_at` | timestamptz | — | NO | — | — | Planned end |
| `required_workers` | integer | `1` | NO | — | — | Number of employees requested |
| `comment` | text | — | YES | — | — | Additional instructions |
| `created_at` | timestamptz | `now()` | NO | — | — | Creation time |
| `updated_at` | timestamptz | `now()` | NO | — | — | Last update time |

#### Constraints

| Name | Type | Definition |
|---|---|---|
| `jobs_pkey` | PRIMARY KEY | `(id)` |
| `jobs_number_key` | UNIQUE | `(number)` |
| `fk_jobs_subdivision_id_subdivisions` | FOREIGN KEY | `(subdivision_id) → subdivisions(id)` |
| `fk_jobs_work_type_id_work_types` | FOREIGN KEY | `(work_type_id) → work_types(id)` |
| `fk_jobs_created_by_user_id_users` | FOREIGN KEY | `(created_by_user_id) → users(id)` |
| `jobs_planned_time_check` | CHECK | `planned_end_at > planned_start_at` |
| `jobs_required_workers_check` | CHECK | `required_workers > 0` |

#### Relations

| Parent | Child | Type |
|---|---|---|
| `subdivisions.id` | `jobs.subdivision_id` | One to many |
| `work_types.id` | `jobs.work_type_id` | One to many |
| `users.id` | `jobs.created_by_user_id` | One to many |

### job_assignments

Associates a worker with a job and stores the assignment workflow. For self-claimed shifts, `assigned_by_user_id` is empty.

#### Columns

| Name | Type | Default | Nullable | Children | Parents | Comment |
|---|---|---|---|---|---|---|
| `id` | uuid | `gen_random_uuid()` | NO | `attendance_events.job_assignment_id`, `notifications.job_assignment_id` | — | Primary key |
| `job_id` | uuid | — | NO | — | `jobs.id` | Job being assigned |
| `employee_id` | uuid | — | NO | — | `employees.id` | Assigned worker |
| `assigned_by_user_id` | uuid | — | YES | — | `users.id` | Manager who made the assignment; empty for self-claim |
| `finished_by_user_id` | uuid | — | YES | — | `users.id` | User who closed the assignment, if applicable |
| `assignment_source` | `assignment_source` | — | NO | — | — | `SELF_CLAIM` or `BRANCH_MANAGER` |
| `status` | `assignment_status` | Set by backend | NO | — | — | Current assignment state |
| `assigned_at` | timestamptz | `now()` | NO | — | — | Assignment time |
| `consent_deadline_at` | timestamptz | — | YES | — | — | Response deadline for a manager assignment |
| `consented_at` | timestamptz | — | YES | — | — | When the worker accepted the assignment |
| `attendance_confirmed_at` | timestamptz | — | YES | — | — | When the worker confirmed they will attend |
| `finished_at` | timestamptz | — | YES | — | — | When the assignment was closed |
| `finish_reason` | text | — | YES | — | — | Reason for cancellation, no-show, or other closure |

#### Constraints

| Name | Type | Definition |
|---|---|---|
| `job_assignments_pkey` | PRIMARY KEY | `(id)` |
| `fk_job_assignments_job_id_jobs` | FOREIGN KEY | `(job_id) → jobs(id)` |
| `fk_job_assignments_employee_id_employees` | FOREIGN KEY | `(employee_id) → employees(id)` |
| `fk_job_assignments_assigned_by_user_id_users` | FOREIGN KEY | `(assigned_by_user_id) → users(id)` |
| `fk_job_assignments_finished_by_user_id_users` | FOREIGN KEY | `(finished_by_user_id) → users(id)` |

#### Relations

| Parent | Child | Type |
|---|---|---|
| `jobs.id` | `job_assignments.job_id` | One to many |
| `employees.id` | `job_assignments.employee_id` | One to many |
| `users.id` | `job_assignments.assigned_by_user_id` | One to many; optional manager |
| `users.id` | `job_assignments.finished_by_user_id` | One to many; optional closer |

### attendance_events

Stores actual shift start and end marks. A manual mark requires a reason. `occurred_at` is the event time; `recorded_at` is when the server saved it. They may differ for offline synchronization or delayed manual entry.

#### Columns

| Name | Type | Default | Nullable | Children | Parents | Comment |
|---|---|---|---|---|---|---|
| `id` | uuid | `gen_random_uuid()` | NO | — | — | Primary key |
| `job_assignment_id` | uuid | — | NO | — | `job_assignments.id` | Assignment being recorded |
| `event_type` | `attendance_event_type` | — | NO | — | — | `START` or `END` |
| `method` | `attendance_method` | — | NO | — | — | `QR` or `MANUAL` |
| `occurred_at` | timestamptz | — | NO | — | — | Actual time of the mark |
| `recorded_by_user_id` | uuid | — | NO | — | `users.id` | Worker or manager who submitted the mark |
| `manual_reason` | text | — | YES | — | — | Required when `method = MANUAL` |
| `recorded_at` | timestamptz | `now()` | NO | — | — | Time saved by the server |

#### Constraints

| Name | Type | Definition |
|---|---|---|
| `attendance_events_pkey` | PRIMARY KEY | `(id)` |
| `fk_attendance_events_job_assignment_id_job_assignments` | FOREIGN KEY | `(job_assignment_id) → job_assignments(id)` |
| `fk_attendance_events_recorded_by_user_id_users` | FOREIGN KEY | `(recorded_by_user_id) → users(id)` |
| `attendance_events_manual_reason_check` | CHECK | `method <> 'MANUAL' OR manual_reason IS NOT NULL` |

#### Relations

| Parent | Child | Type |
|---|---|---|
| `job_assignments.id` | `attendance_events.job_assignment_id` | One to many |
| `users.id` | `attendance_events.recorded_by_user_id` | One to many |

### notifications

Stores in-app notifications. `read_at` is empty until the user reads a notification. Job references are optional for general notifications.

#### Columns

| Name | Type | Default | Nullable | Children | Parents | Comment |
|---|---|---|---|---|---|---|
| `id` | uuid | `gen_random_uuid()` | NO | — | — | Primary key |
| `user_id` | uuid | — | NO | — | `users.id` | Recipient |
| `type` | `notification_type` | — | NO | — | — | Notification category |
| `title` | text | — | NO | — | — | Short notification title |
| `body` | text | — | NO | — | — | Notification message |
| `job_id` | uuid | — | YES | — | `jobs.id` | Related job, when applicable |
| `job_assignment_id` | uuid | — | YES | — | `job_assignments.id` | Related assignment, when applicable |
| `created_at` | timestamptz | `now()` | NO | — | — | Creation time |
| `read_at` | timestamptz | — | YES | — | — | When the user read it |

#### Constraints

| Name | Type | Definition |
|---|---|---|
| `notifications_pkey` | PRIMARY KEY | `(id)` |
| `fk_notifications_user_id_users` | FOREIGN KEY | `(user_id) → users(id)` |
| `fk_notifications_job_id_jobs` | FOREIGN KEY | `(job_id) → jobs(id)` |
| `fk_notifications_job_assignment_id_job_assignments` | FOREIGN KEY | `(job_assignment_id) → job_assignments(id)` |

#### Relations

| Parent | Child | Type |
|---|---|---|
| `users.id` | `notifications.user_id` | One to many |
| `jobs.id` | `notifications.job_id` | One to many; optional related job |
| `job_assignments.id` | `notifications.job_assignment_id` | One to many; optional related assignment |

## Enums

| Name | Values | Purpose |
|---|---|---|
| `user_status` | `ACTIVE`, `BLOCKED` | Account availability |
| `user_role` | `ADMIN`, `MANAGER`, `WORKER` | User permissions |
| `employee_status` | `PENDING_REVIEW`, `VERIFIED`, `REJECTED` | Questionnaire review |
| `subdivision_status` | `ACTIVE`, `BLOCKED` | Subdivision availability |
| `job_status` | `CREATED`, `CLOSED`, `CANCELLED` | Job lifecycle |
| `assignment_source` | `SELF_CLAIM`, `BRANCH_MANAGER` | How the worker got the shift |
| `assignment_status` | `PENDING_CONSENT`, `ACTIVE`, `FINISHED`, `CANCELLED`, `NO_SHOW` | Assignment lifecycle |
| `attendance_event_type` | `START`, `END` | Start or end mark |
| `attendance_method` | `QR`, `MANUAL` | How the mark was recorded |
| `notification_type` | `ASSIGNMENT_RECEIVED`, `SHIFT_REMINDER`, `ASSIGNMENT_CANCELLED`, `NEW_AVAILABLE_JOB`, `QUESTIONNAIRE_REVIEWED` | In-app notification category |

## Relations

| Parent | Child | Type |
|---|---|---|
| `users.id` | `employees.user_id` | One to zero-or-one |
| `users.id` | `employees.reviewed_by_user_id` | One to many |
| `users.id` | `manager_subdivisions.manager_id` | One to many |
| `subdivisions.id` | `manager_subdivisions.subdivision_id` | One to many |
| `subdivisions.id` | `jobs.subdivision_id` | One to many |
| `work_types.id` | `jobs.work_type_id` | One to many |
| `users.id` | `jobs.created_by_user_id` | One to many |
| `jobs.id` | `job_assignments.job_id` | One to many |
| `employees.id` | `job_assignments.employee_id` | One to many |
| `users.id` | `job_assignments.assigned_by_user_id` | One to many |
| `users.id` | `job_assignments.finished_by_user_id` | One to many |
| `job_assignments.id` | `attendance_events.job_assignment_id` | One to many |
| `users.id` | `attendance_events.recorded_by_user_id` | One to many |
| `users.id` | `notifications.user_id` | One to many |
| `jobs.id` | `notifications.job_id` | One to many |
| `job_assignments.id` | `notifications.job_assignment_id` | One to many |

## ER Diagram

```mermaid
erDiagram
    USERS ||--o| EMPLOYEES : has_profile
    USERS |o--o{ EMPLOYEES : reviews
    USERS ||--o{ MANAGER_SUBDIVISIONS : manages
    SUBDIVISIONS ||--o{ MANAGER_SUBDIVISIONS : grants_access
    SUBDIVISIONS ||--o{ JOBS : contains
    WORK_TYPES ||--o{ JOBS : defines
    USERS ||--o{ JOBS : creates
    JOBS ||--o{ JOB_ASSIGNMENTS : has
    EMPLOYEES ||--o{ JOB_ASSIGNMENTS : receives
    USERS |o--o{ JOB_ASSIGNMENTS : assigns
    USERS |o--o{ JOB_ASSIGNMENTS : closes
    JOB_ASSIGNMENTS ||--o{ ATTENDANCE_EVENTS : records
    USERS ||--o{ ATTENDANCE_EVENTS : submits
    USERS ||--o{ NOTIFICATIONS : receives
    JOBS |o--o{ NOTIFICATIONS : refers_to
    JOB_ASSIGNMENTS |o--o{ NOTIFICATIONS : refers_to
```

## Notes

- The organization itself is fixed by the diploma scope; subdivision records represent individual stores or other work locations.
- A manager's scope is checked through `manager_subdivisions`.
- A worker's questionnaire is stored in `employees`; only `VERIFIED` workers can receive or claim shifts.
- The source requirements ask whether the worker is currently employed by Komandor. The current ER model does not include that field; add `is_current_komandor_employee boolean NOT NULL` to `employees` if this requirement remains in scope.
- Shift history is derived from `jobs`, `job_assignments`, and `attendance_events`; it does not need a separate history table.
- `attendance_events.occurred_at` stores the actual mark time, while `recorded_at` stores when the backend received it.
- Push delivery requires device tokens in addition to the in-app `notifications` table.

