CREATE TYPE user_status AS ENUM (
    'active',
    'blocked'
);

CREATE TYPE user_role AS ENUM (
    'admin',
    'manager',
    'worker'
);

CREATE TABLE users (
    id UUID PRIMARY KEY,

    phone_number VARCHAR(16) NOT NULL UNIQUE,
    full_name VARCHAR(255) NOT NULL,
    photo_url TEXT,

    status user_status NOT NULL DEFAULT 'active',
    role user_role NOT NULL DEFAULT 'worker',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_users_phone_number
        CHECK (phone_number ~ '^\+[1-9][0-9]{0,14}$'),

    CONSTRAINT chk_users_full_name
        CHECK (LENGTH(TRIM(full_name)) > 0)
);

CREATE FUNCTION users_set_updated_at()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$;

CREATE TRIGGER trg_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION users_set_updated_at();
