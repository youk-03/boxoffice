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

### First working version (MVP)
The end of step 2 (section 7): list shows, see details and free places, reserve (all-or-nothing, max N), check status, cancel, holds expire. Seated **and** standing zones. Everything in Postgres, protected against double-booking and overselling, and tested. No payment, emails, stats or Kubernetes yet.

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

Rule of thumb: **the hall** describes what physically exists (always there, show or not); **the show** describes what is sold for one event.

### The building (hall side)
- **Hall:** a venue. Name, address. Has one or more zones.
- **Zone:** a part of a hall. Name (e.g. "Pit", "Balcony left"), type (**seated** or **standing**), capacity.
  For a seated zone, the capacity is the number of its seats.
- **Seat:** one numbered seat in a seated zone (e.g. "A12"). Standing zones have no seats.

### The event (show side)
- **Show:** one event. Name, start time (one timestamp), the hall it takes place in, and N: the maximum places per reservation (set in the seed data until organizers exist).
- **Performer:** an artist or group (name, type of performance…).
- **ShowPerformer:** links shows and performers (many-to-many).
- **ZonePrice:** the price of one zone for one show (show + zone + price, in cents).
  Like ShowPerformer, it holds a fact that belongs to the *combination* of two things.

### The sale
- **Reservation:** the "basket". One per purchase attempt. Contains the show, the status, when it expires (`expires_at`), and the email (empty until payment).
  The API gives its id to the client, and the client uses it to pay or cancel.
- **Ticket:** one place in a reservation. Columns include the show, `zone_id` (always set), `seat_id` (set for seated, empty for standing) and `reservation_id`. Up to N tickets per reservation.
  - Ticket rows are created **only when someone reserves** (seated and standing alike). No row = the place is free.
  - **Seated:** free seats = seats of the zone with no ticket for this show (anti-join). A unique constraint on (show, seat) makes the database reject a second ticket for the same seat.
  - **Standing:** free places = zone capacity − number of tickets in that zone for this show.
  - Consistency rule: if `seat_id` is set, that seat must belong to `zone_id`.

### Relationships
- Hall 1 → many Zone; Zone (seated) 1 → many Seat
- Show many → 1 Hall; Show many ↔ many Performer (via ShowPerformer)
- Show many ↔ many Zone (via ZonePrice)
- Reservation many → 1 Show; Reservation 1 → many Ticket

### Open questions
_None for now._

---

## 4. Reservation lifecycle

A reservation has **4 states**: one waiting state and three final states.

```
                 payment succeeds
            ┌──────────────────────▶ confirmed  (final)
            │
reserve ──▶ held ── 5 minutes pass ──▶ expired    (final)
            │
            └──── user cancels ──────▶ cancelled  (final)
```

| State | How it is reached | Final? | Ticket rows |
|---|---|---|---|
| **held** | The user reserves places (all-or-nothing) | No | Exist, so the places are taken |
| **confirmed** | The payment system reports success while the hold is active | Yes | Kept: they are the sold tickets |
| **expired** | `expires_at` has passed without a successful payment | Yes | Deleted, so the places are free again |
| **cancelled** | The user cancels while the hold is active | Yes | Deleted, so the places are free again |

- A **failed payment is not a state**: the reservation stays `held` and the user can retry until it expires.
- Final states never change. To try again, the user creates a **new** reservation.
- The reservation row itself is always kept, so we have a history of what happened.

### Open questions
_None for now._ (Who makes a hold expire: see section 5, problem 5.)

---

## 5. Hard problems

General rules that come up again and again:
- **Check-then-act:** never check something and then act on it in two separate steps without protection; another request can slip in between.
- **Idempotency:** anything that can be retried or delivered twice must have the same effect when done twice as when done once.
- **Never trust the client:** the server enforces every rule (expiry, availability, prices).
- **Every wait needs a timeout.**
- **Money:** always ask "what if the money moved but our system thinks it didn't?"

| # | Problem | Solution |
|---|---|---|
| 1 | **Double-booking a seat:** two customers reserve the same seat for the same show at the same moment | Unique constraint on Ticket (show, seat): the database rejects the second insert |
| 2 | **Overselling a standing zone:** two customers both count 499/500 and both insert | In one transaction: lock the ZonePrice row for (show, zone) with `SELECT … FOR UPDATE`, count tickets, insert. Later optimization if needed: conditional counter update |
| 3 | **All-or-nothing:** one place fails in a reservation of several | Everything (locks, counts, inserts for seated and standing) runs in one transaction; any failure → `ROLLBACK` |
| 4 | **Guessable reservation ids:** whoever has an id can pay or cancel | Random ids (UUIDs) |
| 5 | **Expiring holds:** time alone does nothing | Both: (a) a background job regularly expires old holds and deletes their tickets; (b) every query treats "held and `expires_at` < now" as expired. Reads only *ignore* expired holds; the reserve path and the job *delete* them. When the job is built: see roadmap (section 7) |
| 6 | **Two state changes at once** (e.g. expiry and a late payment success) | State changes are conditional: "set status to X **only if** it is still held". The update that affects 0 rows lost and must handle it |
| 7 | **Late payment:** charged, but the success arrives after expiry | Try to re-insert the tickets: if all places are still free → confirm, otherwise → automatic refund |
| 8 | **Double "pay" click / retries** | The reservation id is an idempotency key: the payment system charges a reservation only once and answers repeats with the first result |
| 9 | **Lost connection after paying** | The customer can ask for the reservation's status by id (see section 6) |
| 10 | **Duplicate messages** (at-least-once delivery) | Every message handler is idempotent (e.g. confirming an already confirmed reservation does nothing). Details in step 5 |
| 11 | **A service is down** | JetStream stores messages; the service catches up when it comes back. Sales continue |
| 12 | **Money moved but our system disagrees** | Record "payment started" before calling the payment system; never ignore a payment result; later: a reconciliation job comparing payment records with our database |

---

## 6. API

Drafted by Claude from sections 2–5, reviewed by the user. Request and response bodies are designed in the step that builds each endpoint.

### Endpoints

| Method | Path | What it does | Step |
|---|---|---|---|
| `GET` | `/v1/shows` | List shows: `{"shows": [...]}` | 1 |
| `GET` | `/v1/shows/{id}` | One show: performers, hall, zones with their prices | 2 |
| `GET` | `/v1/shows/{id}/availability` | Per zone: free seats (seated) or places left (standing). Feeds the seat map | 2 |
| `POST` | `/v1/reservations` | Reserve places for a show (all-or-nothing). Returns the reservation id, status `held` and `expires_at` | 2 |
| `GET` | `/v1/reservations/{id}` | A reservation's status and tickets (lets a customer check after a lost connection) | 2 |
| `POST` | `/v1/reservations/{id}/cancel` | Cancel a held reservation | 2 |
| `POST` | `/v1/reservations/{id}/payment` | Pay a held reservation, with the customer's email. Idempotent: a repeat returns the first result | 5 |
| `GET` | `/healthz` | "Is the api alive?" Used by Kubernetes to restart it if not | 3 |

### Conventions
- **JSON everywhere**, field names in `snake_case` (e.g. `expires_at`).
- **Times** in RFC 3339, UTC (e.g. `"2026-12-20T20:00:00Z"`).
- **Lists are wrapped** in an object (`{"shows": [...]}`), see the decision log.
- **Errors** have one shape: `{"error": {"code": "seat_taken", "message": "Seat A12 is no longer available"}}`.
- **Status codes:**
  - `200 OK`: success; `201 Created`: a reservation was created
  - `400 Bad Request`: malformed input (missing field, more than N places…)
  - `404 Not Found`: unknown show or reservation
  - `409 Conflict`: the request is valid but the current state forbids it (place taken, sold out, reservation no longer held)
  - `500 Internal Server Error`: something broke on our side (e.g. database unreachable). The details go to the logs, never to the client

### Response bodies
Filled in by the step that builds each endpoint.

**`GET /v1/shows`** (step 1): a summary of each show, earliest first.
```json
{"shows": [
  {"id": 1, "name": "Rock Night", "start_time": "2027-03-12T19:30:00Z",
   "performers": ["Luna", "The Foxes"], "hall": "Olympia"}
]}
```

**`GET /v1/shows/{id}`** (step 2): one show, not wrapped. Performers sorted by name; only the zones that have a price for this show, sorted by id. Empty lists are `[]`, never `null`.
```json
{
  "id": 1, "name": "Rock Night", "start_time": "2027-03-12T19:30:00Z",
  "performers": [{"name": "Luna", "type": "singer"}, {"name": "The Foxes", "type": "band"}],
  "hall": {"name": "Olympia", "address": "28 boulevard des Capucines, 75009 Paris"},
  "zones": [
    {"id": 1, "name": "Orchestra", "type": "seated", "capacity": 20, "price_cents": 6500},
    {"id": 3, "name": "Pit", "type": "standing", "capacity": 50, "price_cents": 3500}
  ]
}
```
Errors: `400 invalid_show_id` (the id is not an integer), `404 show_not_found`, `405 method_not_allowed`, `500 internal_error`.

### Why these choices
- **Cancel is `POST …/cancel`, not `DELETE`:** the reservation is not deleted, it changes state (it stays in history as `cancelled`).
- **Payment is a sub-resource of the reservation:** the reservation id in the path is also the idempotency key.
- **Availability is a separate endpoint from the show:** show details rarely change, availability changes every second. Keeping them apart lets clients refresh only what changes.

---

## 7. Roadmap

Drafted by Claude, reviewed by the user. A step is **done** only when everything in its "Done when" is true, including tests and failure cases. Then commit, and only then start the next step.

### Step 1: Go + REST (fixed list)
- **Build:** the api program, `GET /v1/shows` returning a hardcoded list in the wrapped format.
- **Layout:** `go.mod` (module `github.com/youk-03/boxoffice`), `cmd/api/main.go` (server setup), `internal/api/` organized by layer: `model/` (`show.go`), `usecase/` (`show_usecase.go`), `repository/` (`show_repository.go`, returns the hardcoded list until step 2) and `handler/` (`show_handler.go`, `error.go`, `show_handler_test.go`). The `handler` package registers the routes through `RegisterRoutes(mux)`, so its tests can go through the real routing. Standard library only, Go 1.22+ method routing (`"GET /v1/shows"`).
- **Who writes what:** Claude writes `go.mod` and `main.go` with explanations; the user writes the `Show` struct, the use case, the repository and the handler, with examples from Claude. Claude also writes the JSON error code, the sample data and the tests; the user reviews them.
- **Learn:** Go project layout, `net/http`, structs and JSON tags, tests with `net/http/httptest`.
- **Done when:**
  - `curl localhost:8080/v1/shows` returns the list, with the agreed JSON shape (snake_case, RFC 3339 times).
  - Wrong method returns `405` with the error shape.
  - Tests cover: success response (status, `Content-Type`, body), wrong method.

### Step 2: Postgres + Docker (the core)
- **Build:** the schema from section 3, seed data (halls, zones, seats, shows), and the step-2 endpoints from section 6. Postgres runs in Docker.
- **Learn:** SQL schema design, constraints, transactions, `SELECT … FOR UPDATE`, anti-joins, `EXPLAIN`, Go's `database/sql`.
- **Done when:**
  - All step-2 endpoints work against a real database.
  - Problems 1–6 of section 5 are handled: unique constraint, zone lock, all-or-nothing, UUIDs, lazy expiry + background job, conditional state changes.
  - Error cases return the right codes: `400`, `404`, `409`, `500`.
  - Tests cover each endpoint, each error case, and **concurrency**: many simultaneous reservations for the same seat (exactly one wins) and for the last standing places (never more than capacity).

### Step 3: Kubernetes with kind
- **Build:** a Dockerfile for the api, a kind cluster, plain Kubernetes manifests for the api and Postgres. `GET /healthz`.
- **Learn:** images, pods, deployments, services, probes.
- **Done when:** the api runs in the cluster with 2 copies, talks to Postgres, restarts by itself if killed, and the concurrency tests still pass against it.

### Step 4: Helm + CloudNativePG
- **Build:** a Helm chart for the api; Postgres installed with the CNPG operator (3 instances).
- **Learn:** charts, values, operators, replicas, failover.
- **Done when:** everything installs with Helm commands; killing the main Postgres instance triggers a failover and the api recovers.

### Step 5: payment-sim + NATS
- **Build:** the payment-sim service, NATS JetStream, `POST /v1/reservations/{id}/payment`, the reserve → pay → confirm flow.
- **Learn:** publishing and consuming events, at-least-once delivery, idempotency.
- **Done when:** problems 7–12 of section 5 are handled (late payment, idempotency key, duplicate messages, service down, "payment started" record); tests cover duplicate messages and late payment.

### Step 6: notifier + stats
- **Build:** the notifier (confirmation email, simulated) and stats (tickets sold per show) services, both reacting to the same "confirmed" event.
- **Learn:** several consumers of one event, eventual consistency.
- **Done when:** one confirmation produces exactly one email and one stats update, even if the event is delivered twice.

### Step 7: Production tooling
- **Build:** Prometheus + Grafana metrics, GitHub Actions (tests on every push), later Argo CD.
- **Done when:** every push runs all tests automatically; a dashboard shows requests, errors and reservations.

### Bonus (after step 7, in any order)
- Customer accounts and authentication; organizer role; virtual waiting room; reconciliation job; gRPC between services.

### Time tracking
Re-estimated after step 1, in hours of actual work. Step 1 had no new tools and a lot of help; steps that bring new technology (SQL and concurrency, Kubernetes, NATS) will be slower per line of code.

| Step | First estimate | Re-estimate (after step 1) | Actual |
|---|---|---|---|
| 1 | ~1 week | | ~2 h |
| 2 | 3–4 weeks | 20–30 h | |
| 3 | 1–2 weeks | 6–10 h | |
| 4 | 2 weeks | 8–12 h | |
| 5 | 3–4 weeks | 20–30 h | |
| 6 | 1–2 weeks | 6–10 h | |
| 7 | 2–4 weeks | 10–15 h | |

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
| Capacity belongs to the Zone (hall), not to the show | It's a physical property of the building |
| Prices are stored per show and per zone (ZonePrice), with a foreign key to Zone | The organizer sets prices per event; a foreign key prevents prices pointing to zones that don't exist |
| A Reservation has one row per Ticket, not a list inside the reservation | Databases store one value per column; separate rows can be queried, counted and constrained |
| Ticket rows are created only on reservation, for seated and standing zones (replaces an earlier idea: pre-created inventory rows for seated zones) | Reserving is the same operation (insert) for both zone types; a unique constraint on (show, seat) prevents double-booking; no rows to generate when a show is created. Cost: "which seats are free?" needs an anti-join, which is fine if written efficiently |
| Expired and cancelled reservations delete their ticket rows but keep the reservation row | Deleting the tickets frees the places (the unique constraint would block them otherwise); keeping the reservation keeps a history |
| A payment success that arrives after the hold expired: confirm if all the places are still free, otherwise refund automatically | Never keep money without giving a ticket. Pausing the clock was rejected: if the payment never answers, the places could stay blocked forever |
| Each payment request carries the reservation id as an idempotency key; the payment system charges a given reservation only once and answers repeats with the first result | Protects against double clicks and retries: doing it twice has the same effect as once |
| Standing zones: lock the ZonePrice row for (show, zone) with `SELECT … FOR UPDATE`, then count tickets and insert, in one transaction | Closes the "check-then-act" gap; locks only what is fought over, so other zones and shows never wait; tickets stay the single source of truth. A conditional counter update is a possible later optimization if load tests show lock contention |
| Holds expire both lazily (queries ignore expired holds; the reserve path deletes them) and through a background job | Lazy expiry keeps every read correct; the job cleans up abandoned holds that nobody looks at again and, later, can announce expiries to other services |
| State changes are conditional ("only if still held") | Two actions on the same reservation at once (e.g. expiry and a late payment) must not both win |
| N (max places per reservation) is stored per show | Different shows can have different limits; organizers will edit it later |
| The background expiry job is built in step 2 | It is small, fixes abandoned holds right away, and is a first exercise with goroutines |
| The MVP is the end of step 2, with both seated and standing zones | Both are already designed; adding one later would mean reworking the reservation code |
| Reservations are all-or-nothing (seated and standing) | Customers buying several places usually want all of them (e.g. sitting together), as on big ticket sites; it also fits a single database transaction |
| Code is organized by layer (`model`, `handler`, `usecase`, `repository`) inside one folder per service (`internal/api/`), not by feature | Same architecture as an earlier project, so it is already familiar, and it separates HTTP, logic and SQL clearly. One folder per service keeps the four programs from mixing |
| Clean architecture from step 1: handler → use case → interface ← repository, even with a hardcoded list | Practising clean architecture is a main goal of the project; moving to Postgres in step 2 then only needs a new repository and its wiring in `main.go` |
| Postgres driver: pgx v5 used through `database/sql` (its `stdlib` adapter) | pgx is the maintained, most used Postgres driver; going through `database/sql` keeps the code close to what any Go SQL code looks like, as the roadmap asks. lib/pq is in maintenance mode; sqlx and native pgx were rejected to learn `database/sql` itself |
| Schema and sample data are plain `.sql` files in `db/init/`, run by the Postgres image on an empty volume | No migration tool to learn before step 4; the data is throwaway, so a reset (`docker compose down -v`) is enough. To revisit when the database must keep its data |
| `context.Context` is the first parameter from the handler down to the repository | When a client disconnects, its database query stops too, instead of holding a pooled connection |
| Each use case declares its own small interface (`ShowFinder`, `ShowDetailFinder`), even when one repository implements several | A use case depends only on what it calls, and a test fake only implements that (interface segregation) |
| The list and the details of a show are separate types (`Show`, `ShowDetails`) | The list is a summary and the details a full view; they grow differently, and a value is never half-filled. Cost: a few fields written twice |
| Prices are integers in cents (`price_cents`), in one currency (EUR) | Floats cannot represent money exactly; integers are exact and simple in Go and SQL. A currency field can be added if the app ever sells in several |
| `zone_price` stores the hall and has composite foreign keys to `show (id, hall_id)` and `zone (id, hall_id)` | The database itself rejects a price for a zone of another hall; an `if` in Go would not protect against other writers or bugs |
