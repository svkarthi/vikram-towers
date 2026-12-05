-- +goose Up
CREATE TABLE room_types (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    max_adults INTEGER NOT NULL CHECK (max_adults >= 1),
    max_children INTEGER NOT NULL DEFAULT 0 CHECK (max_children >= 0),
    base_tariff_paise BIGINT NOT NULL CHECK (base_tariff_paise >= 0),
    currency_code TEXT NOT NULL DEFAULT 'INR',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    version INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_room_types_name_lower ON room_types (LOWER(name));

CREATE TABLE rooms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_number TEXT NOT NULL,
    floor TEXT NOT NULL DEFAULT '',
    room_type_id UUID NOT NULL REFERENCES room_types(id) ON DELETE RESTRICT,
    operational_status TEXT NOT NULL DEFAULT 'available'
        CHECK (operational_status IN ('available', 'occupied', 'dirty', 'cleaning', 'maintenance', 'out_of_service')),
    notes TEXT NOT NULL DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    version INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_rooms_room_number_lower ON rooms (LOWER(room_number));
CREATE INDEX idx_rooms_room_type_id ON rooms (room_type_id);
CREATE INDEX idx_rooms_operational_status ON rooms (operational_status);

CREATE TABLE room_status_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    previous_status TEXT NOT NULL,
    new_status TEXT NOT NULL,
    reason TEXT NOT NULL DEFAULT '',
    changed_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_room_status_history_room_id ON room_status_history (room_id, created_at DESC);

CREATE TABLE guests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    guest_ref TEXT NOT NULL UNIQUE,
    full_name TEXT NOT NULL,
    phone TEXT NOT NULL,
    email TEXT NOT NULL DEFAULT '',
    address TEXT NOT NULL DEFAULT '',
    nationality TEXT NOT NULL DEFAULT '',
    id_doc_type TEXT NOT NULL DEFAULT '',
    id_doc_masked TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    version INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_guests_full_name_lower ON guests (LOWER(full_name));
CREATE INDEX idx_guests_phone ON guests (phone);

-- +goose Down
DROP TABLE IF EXISTS guests;
DROP TABLE IF EXISTS room_status_history;
DROP TABLE IF EXISTS rooms;
DROP TABLE IF EXISTS room_types;
