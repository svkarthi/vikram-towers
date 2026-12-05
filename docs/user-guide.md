# Vikram Towers — Staff User Guide

This guide explains how to set up and use the **Vikram Towers** Hotel Management System across the **Web App** and **Android App**.

---

## 1. Staff Roles & Permissions

Every staff member should have their own login account. Permissions are enforced by the backend API:

| Role | Access & Responsibilities |
| --- | --- |
| **Administrator** | Full access: Hotel Settings, Staff Accounts & Roles, Room Types/Rooms, Guests, Reservations, Check-In/Out, Billing, Refunds, Housekeeping, and Reports. |
| **Manager** | Operational & reporting access: Room Types/Rooms, Guests, Reservations, Discounts, Check-In/Out, Billing, Refunds, Housekeeping, and Occupancy/Revenue Reports. |
| **Receptionist** | Front-desk operations: View Rooms & update status, Register/Search Guests, Create/Cancel Reservations, Check-In/Out, Generate Invoices, and Record Cash/Other Payments. |
| **Housekeeping** | Room readiness: View Dashboard, View Room Status Board, Update Room Operational Status, Complete Cleaning Tasks, and Report/Resolve Maintenance Issues. *(Cannot view guest personal details or financial reports.)* |

---

## 2. First-Time Setup (Administrator)

Complete these 4 steps once before taking live bookings:

1. **Configure Hotel Settings (`/settings`):**
   - Enter your **Hotel Name**, **Address**, **Phone**, **Check-In / Check-Out Times** (e.g. `12:00` / `11:00`), and **Invoice Prefix** (e.g. `VT`).
   - Set **Tax Rate (%)** to `0` if you do not charge tax, or enter your applicable percentage (e.g. `12`).
   - Click **Save Settings**.
2. **Create Room Types (`/rooms` -> `+ Room Type`):**
   - Add each room category (e.g. *Standard Non-AC*, *Deluxe AC*, *Family Suite*) with max adults, max children, and standard nightly tariff in INR.
3. **Add Physical Rooms (`/rooms` -> `+ Add Room`):**
   - Add each room number (e.g. `101`, `102`, `201`), floor/wing, and select its Room Type.
4. **Create Staff Accounts (`/staff` -> `+ Add Staff`):**
   - Create individual logins for each manager, receptionist, and housekeeping staff member (passwords must be at least 10 characters).
   - Recommended: Create your own personal Administrator account, sign in with it, and **Deactivate** the initial seeded admin account.

---

## 3. Daily Front-Desk Workflows (Web App)

### Dashboard (`/`)
Shows live operational numbers calculated directly from PostgreSQL:
- **Occupancy %** and occupied vs. total active rooms
- **Available Rooms** and rooms in **Maintenance / Out of Service**
- **Needs Cleaning** (dirty or currently being cleaned)
- **Today's Collections** (net payments received today) and total **Outstanding Balance**
- **Expected Arrivals**, **Checked In Today**, and **Checked Out Today**

### Registering & Searching Guests (`/guests`)
1. Use the search bar to look up returning guests by **name**, **phone number**, or **`GST-` reference**.
2. Click **Register Guest** to add a new guest.
   - Only Full Name and Phone are required.
   - If you enter an ID document number (e.g. Aadhaar / Passport), the system **automatically masks it** (keeping only the last 4 digits) to protect guest privacy.

### Creating a Walk-In or Advance Reservation (`/reservations`)
1. Click **New Reservation / Walk-In**.
2. Select **Check-In Date** and **Check-Out Date**.
   - The system uses half-open intervals `[Check-In, Check-Out)`: a guest checking out on Dec 7 does **not** block a new guest checking in on Dec 7.
3. Select the **Guest** and check one or more **Available Rooms**.
   - Rooms that are already booked for overlapping dates, or are in **Maintenance / Out of Service**, will not appear.
   - Even if two staff members try to book the same room at the exact same second, the database prevents double-booking and returns `ROOM_UNAVAILABLE`.
4. Choose the **Booking Source** (`Walk-In`, `Phone`, `Website`, `Other`), guest count, and optional notes, then click **Confirm Booking**.

### Modifying or Cancelling a Reservation
- Click **Cancel** on any `pending` or `confirmed` booking and enter a cancellation reason.
- Cancelling immediately releases the room(s) so they can be booked by another guest.

### Check-In & Check-Out (`/reservations`)
- **Check In:** Click **Check In** on a confirmed reservation.
  - The room must currently be operationally **Available** (not `Dirty` or `Maintenance`).
  - Check-in records the timestamp and staff member, and automatically changes the room status to **Occupied**.
- **Check Out:** Click **Check Out** on a checked-in stay.
  - Check-out records the timestamp and staff member, changes the room status to **Dirty**, and **automatically creates a high-priority Housekeeping cleaning task** for turnover.

### Billing, Cash Payments & Printable Receipts (`/billing`)
1. From **Reservations**, click **Bill** on any booking (or open **Billing & Receipts** from the sidebar).
2. Click **Open / Pay** on an invoice to view all charges and payments:
   - **Record Payment:** Enter the amount received in INR. Payment method defaults to **Cash** (you can also select `UPI`, `Bank Transfer`, `Card (External Ref)`, or `Other`). Partial payments and multiple payments (e.g. advance at check-in + balance at check-out) are fully supported.
   - **Add Extra Charge:** Add optional line items for **Food**, **Extra Person**, **Service**, or **Other**; totals and balance recalculate automatically.
   - **Print Receipt:** Click **Print Receipt** to print or save a PDF receipt showing your hotel header, line items, payments, and balance.
   - **Refund (Manager / Admin only):** Completed payments are never silently deleted or overwritten. Managers and Administrators can click **Refund** on a payment to record an immutable refund entry with an audit trail.

---

## 4. Housekeeping & Maintenance Workflows

### Room Status Board (`/rooms`)
Every room displays both a **text label and icon** (not color alone):
- **Available** — Ready for guest check-in
- **Occupied** — Guest currently checked in
- **Dirty** — Needs cleaning (automatically set on check-out)
- **Cleaning** — Housekeeping currently working in the room
- **Maintenance** — Repair needed (blocks new bookings)
- **Out of Service** — Temporarily removed from inventory (blocks new bookings)

### Cleaning Tasks (`/housekeeping` -> Cleaning Tasks)
1. Click **Start** when beginning to clean a room -> room automatically updates to **Cleaning**.
2. Click **Mark Clean** when finished -> room automatically updates back to **Available** for the front desk.
3. Supervisors can optionally click **Mark Inspected** for final sign-off.

### Maintenance Issues (`/housekeeping` -> Maintenance Issues)
1. Click **Report Maintenance Issue**, pick the room, enter the issue title/severity, and optionally check **Mark room Out of Service**.
2. The room immediately moves to **Maintenance** (or **Out of Service**) and cannot be double-booked.
3. Once repaired, click **Resolve** -> when no open issues remain on that room, the room moves to **Dirty** so housekeeping can clean it before returning it to service.

---

## 5. Manager & Owner Reports (`/reports`)

Available to **Administrators** and **Managers**:
- Pick any **From** and **To** date range to view:
  - **Period Occupancy %** and booked vs. available room-nights.
  - **Billed Revenue** (total invoiced in the period) vs. **Net Collections** (actual cash/other payments received minus refunds).
  - **Outstanding Balance** across all open/partially paid invoices.
  - **Collections by Payment Method** (Cash, UPI, Bank Transfer, Card, Other).

---

## 6. Using the Android App

1. Download the latest `vikram-towers-<version>.apk` from your GitHub repository's **Releases** page and install it on staff Android phones.
2. Sign in with your staff email and password (auth tokens are stored securely in Android Keystore).
3. From the Android Home screen, staff can:
   - View live **Available**, **Occupied**, **Cleaning**, and **Today Cash** counters.
   - Open **Room Status Board** to filter rooms and tap any room to update its status.
   - Open **Housekeeping Tasks** to Start Cleaning, Mark Clean, or Mark Inspected.
   - Open **Reservations & Walk-In** to create walk-in bookings and perform Check-In / Check-Out.
   - Open **Cash Payments & Bills** to view balances and record cash receipts.
   - Open **Guest Search & Register** to look up or register guests.
4. The app is **online-first**: if the phone loses internet connectivity, it shows a clear network error with a **Retry** button and never fakes a successful write.
