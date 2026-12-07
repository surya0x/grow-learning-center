package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createGrowTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
alter table users
	add column if not exists public_id text,
	add column if not exists role text not null default 'student',
	add column if not exists parent_id bigint references users(id),
	add column if not exists nik_enc text not null default '',
	add column if not exists phone_enc text not null default '',
	add column if not exists address_enc text not null default '',
	add column if not exists totp_secret_enc text not null default '',
	add column if not exists totp_enabled boolean not null default false;
create unique index if not exists users_public_id_unique on users(public_id);
create index if not exists users_role_index on users(role);
create index if not exists users_parent_id_index on users(parent_id);

create table if not exists classes (
	id bigserial primary key,
	public_id text not null unique,
	name text not null,
	teacher_id bigint references users(id),
	capacity int not null default 30,
	created_at timestamptz not null default now(),
	updated_at timestamptz not null default now()
);

create table if not exists schedules (
	id bigserial primary key,
	public_id text not null unique,
	class_id bigint not null references classes(id),
	day_of_week smallint not null,
	start_time time not null,
	end_time time not null,
	created_at timestamptz not null default now(),
	updated_at timestamptz not null default now()
);

create table if not exists modules (
	id bigserial primary key,
	public_id text not null unique,
	class_id bigint not null references classes(id),
	title text not null,
	content_sanitized text not null default '',
	created_at timestamptz not null default now(),
	updated_at timestamptz not null default now()
);

create table if not exists exam_packages (
	id bigserial primary key,
	public_id text not null unique,
	class_id bigint references classes(id),
	title text not null,
	duration_seconds int not null default 3600,
	created_at timestamptz not null default now(),
	updated_at timestamptz not null default now()
);

create table if not exists questions (
	id bigserial primary key,
	public_id text not null unique,
	package_id bigint not null references exam_packages(id),
	stem text not null,
	options jsonb not null default '[]',
	correct_key text not null,
	explanation text not null default '',
	difficulty text not null default 'medium',
	created_at timestamptz not null default now(),
	updated_at timestamptz not null default now()
);

create table if not exists exam_sessions (
	id bigserial primary key,
	public_id text not null unique,
	user_id bigint not null references users(id),
	package_id bigint not null references exam_packages(id),
	status text not null default 'IN_PROGRESS',
	started_at timestamptz not null,
	expires_at timestamptz not null,
	score int,
	submitted_at timestamptz,
	idempotency_key text not null unique,
	created_at timestamptz not null default now(),
	updated_at timestamptz not null default now()
);
create index if not exists exam_sessions_user_id_index on exam_sessions(user_id);

create table if not exists exam_answers (
	id bigserial primary key,
	session_id bigint not null references exam_sessions(id),
	question_id bigint not null references questions(id),
	selected_key text not null default '',
	created_at timestamptz not null default now(),
	updated_at timestamptz not null default now(),
	unique (session_id, question_id)
);

create table if not exists invoices (
	id bigserial primary key,
	public_id text not null unique,
	user_id bigint not null references users(id),
	amount int not null,
	status text not null default 'UNPAID',
	due_date date,
	created_at timestamptz not null default now(),
	updated_at timestamptz not null default now()
);

create table if not exists payments (
	id bigserial primary key,
	public_id text not null unique,
	invoice_id bigint not null references invoices(id),
	amount int not null,
	status text not null default 'PAID',
	idempotency_key text not null unique,
	provider_ref text not null default '',
	created_at timestamptz not null default now(),
	updated_at timestamptz not null default now()
);

create table if not exists attendance (
	id bigserial primary key,
	public_id text not null unique,
	user_id bigint not null references users(id),
	class_id bigint not null references classes(id),
	checked_in_at timestamptz not null default now(),
	method text not null default 'qr',
	created_at timestamptz not null default now()
);

create table if not exists audit_logs (
	id bigserial primary key,
	public_id text not null unique,
	actor_id bigint references users(id),
	action text not null,
	entity text not null,
	entity_id text not null default '',
	detail text not null default '',
	ip_address text not null default '',
	created_at timestamptz not null default now()
);
create index if not exists audit_logs_action_index on audit_logs(action);
create index if not exists audit_logs_created_at_index on audit_logs(created_at);

create table if not exists linking_codes (
	id bigserial primary key,
	student_id bigint not null references users(id),
	code_hash text not null,
	expires_at timestamptz not null,
	attempts int not null default 0,
	used boolean not null default false,
	created_at timestamptz not null default now()
);

-- Append-only audit trail: reject UPDATE and DELETE outright.
create or replace function forbid_audit_mutation() returns trigger
	language plpgsql as $$
begin
	raise exception 'audit_logs is append-only';
end;
$$;
drop trigger if exists audit_logs_no_update on audit_logs;
create trigger audit_logs_no_update before update or delete on audit_logs
	for each row execute function forbid_audit_mutation();
`)
	return err
}
