-- +goose Up
-- Note: btree_gist extension is enabled in 00001_init_extensions.sql.
CREATE TABLE reservations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    confirmation_no TEXT NOT NULL UNIQUE,
    guest_id UUID NOT NULL REFERENCES guests(id) ON DELETE RESTRICT,
    check_in_date DATE NOT NULL,
    check_out_date DATE NOT NULL,
    adults INTEGER NOT NULL CHECK (adults >= 1),
    children INTEGER NOT NULL DEFAULT 0 CHECK (children >= 0),
    booking_source TEXT NOT NULL
        CHECK (booking_source IN ('walk_in', 'phone', 'website', 'other')),
    status TEXT NOT NULL DEFAULT 'confirmed'
        CHECK (status IN ('pending', 'confirmed', 'checked_in', 'checked_out', 'cancelled', 'no_show')),
    discount_paise BIGINT NOT NULL DEFAULT 0 CHECK (discount_paise >= 0),
    currency_code TEXT NOT NULL DEFAULT 'INR',
    notes TEXT NOT NULL DEFAULT '',
    cancellation_reason TEXT NOT NULL DEFAULT '',
    created_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    version INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_reservation_dates CHECK (check_out_date > check_in_date)
);

CREATE INDEX idx_reservations_guest_id ON reservations (guest_id);
CREATE INDEX idx_reservations_status ON reservations (status);
CREATE INDEX idx_reservations_dates ON reservations (check_in_date, check_out_date);

CREATE TABLE reservation_rooms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reservation_id UUID NOT NULL REFERENCES reservations(id) ON DELETE CASCADE,
    room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE RESTRICT,
    stay_period DATERANGE NOT NULL,
    nightly_rate_paise BIGINT NOT NULL CHECK (nightly_rate_paise >= 0),
    currency_code TEXT NOT NULL DEFAULT 'INR',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_stay_period_half_open CHECK (lower_inc(stay_period) AND NOT upper_inc(stay_period) AND NOT isempty(stay_period)),
    -- Concurrency-safe database enforcement: prevents overlapping active reservations for the same room.
    CONSTRAINT no_overlapping_active_room_bookings
        EXCLUDE USING gist (
            room_id WITH =,
            stay_period WITH &&
        ) WHERE (is_active = TRUE)
);

CREATE INDEX idx_reservation_rooms_reservation_id ON reservation_rooms (reservation_id);
CREATE INDEX idx_reservation_rooms_room_id ON reservation_rooms (room_id);

CREATE TABLE reservation_status_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reservation_id UUID NOT NULL REFERENCES reservations(id) ON DELETE CASCADE,
    previous_status TEXT NOT NULL,
    new_status TEXT NOT NULL,
    reason TEXT NOT NULL DEFAULT '',
    changed_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_reservation_status_history_res_id ON reservation_status_history (reservation_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS reservation_status_history;
DROP TABLE IF EXISTS reservation_rooms;
DROP TABLE IF EXISTS reservations;
