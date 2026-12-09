# Boxoffice: design

Living document. We fill it one section at a time and update it when decisions change.
For the "why each technology" overview, see `../boxoffice-overview.md`.

---

## 1. Scope

### In scope
- Customers can list shows.
- Customers can reserve seats or places for a show. A reservation is held for 5 minutes.
- One ticket = one seat (or one standing place).
- A reservation can contain several tickets, up to a maximum N.
- A simulated payment confirms or fails the reservation.
- A confirmed reservation triggers a confirmation email and updates stats.
- Unpaid reservations are released when the hold expires.
- A **held** (unpaid) reservation can be cancelled by the customer; its seats are released.
- Venues can mix **seated** areas (numbered seats) and **standing** areas (capacity only).

### Out of scope (for now)
- A **confirmed** (paid) reservation cannot be cancelled. No refunds.
- No frontend: the app is backend only, tested with `curl`.

### Later (bonus)
- **Customer accounts:** authentication (password hashing, tokens), then authorization.
- **Organizer role:** create shows, set the per-show maximum N. Until then, shows are pre-loaded in the database.
- **Virtual waiting room (queue):** limits how many users can reserve at once when demand is high. Important, but built after the core flow works.

### Open questions
- **MVP:** what does the first working version include (seated only, standing only, or both)? Decide after the roadmap (section 7).
- **Per-show N:** until organizers exist, where does N come from (fixed default, or stored per show)?

---

## 2. User journey

1. _(Later: the user may wait in a virtual queue when many people arrive at once.)_
2. The user opens the show and sees whether seats are still available.
   - None left: the show is shown as **sold out**.
3. The user chooses up to N places:
   - **Seated:** clicks the seats they want on a map of the hall.
   - **Standing:** just picks a number of places (the clickable area is frontend only).
4. The user reserves the chosen places. The availability shown in step 2 may be out of date, so the real check happens here.
   - **All places still free:** they are held for the user (in their basket) for **5 minutes**.
   - **At least one place was taken by someone else:** nothing is held, and the user goes back to step 3 to choose again (all-or-nothing).
5. While the hold is active, the user can:
   - **Cancel:** the places become available again immediately.
   - **Do nothing until the 5 minutes run out:** the hold expires, the places become available again, and the basket is emptied.
6. The user pays and gives their **email address**.
   - **Payment succeeds:** the reservation is confirmed and an email with the tickets is sent.
   - **Payment fails:** the user can retry while the hold is still active. If the hold expires first, the places are released (step 5).

---

## 3. Domain model

_To do._

Notes from earlier discussion:
- A show takes place in one hall.
- Seats belong to the hall, but whether a seat is free depends on the show.
- A show can have several performers, and a performer plays many shows (many-to-many).
- A hall may be split into zones: seated (numbered seats) or standing (capacity).

---

## 4. Reservation lifecycle

_To do._

---

## 5. Hard problems

_To do._

Known so far:
- Seated: two customers must not get the same seat for the same show.
- Standing: we must not sell more places than the zone's capacity.

---

## 6. API

_To do._

---

## 7. Roadmap

_To do._

---

## 8. Decision log

| Decision | Why |
|---|---|
| List endpoints return a wrapped object (`{"shows": [...]}`), not a bare array | Fields like pagination can be added later without breaking clients |
| A show has a single start timestamp (`time.Time` / `timestamptz`), not separate date and time | Sorting and comparisons are simpler, and timezones are handled explicitly |
| Accounts and organizer features come later | Keep the first version focused on the reservation flow |
| Virtual waiting room comes later | Important for real launches, but it's a separate feature on top of the core flow |
| An expired or cancelled hold releases its seats immediately | Seats must not stay blocked by someone who won't pay |
| The customer gives an email address when paying | No accounts yet, and the confirmation email needs an address |
| A failed payment does not release places; only expiry or cancellation does | The user can retry payment while the hold is active, which keeps the lifecycle simple |
| Reservations are all-or-nothing (seated and standing) | Customers buying several places usually want all of them (e.g. sitting together), as on big ticket sites; it also fits a single database transaction |
