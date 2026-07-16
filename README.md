# Hotel Discovery API

REST API for searching and filtering hotels across multiple cities. Built with [go-chi](https://github.com/go-chi/chi).



## AI Usage Disclaimer:
I'm using VSCode with copilot automatically enabled, so inline suggestions helped pre-fill certain parts.

I first started writing out everything by hand -- the structure, the main.go, the handler, etc. Auto-fill helped me in a bunch of places to save time, such as the filtering and json model. After I got most of the code written I started using claude to review + optimize my code, create unit tests, and dockerize the project (including built-in seeding). 

I debated on whether we wanted to keep it simple in-memory (the json_store where i mostly wrote), or in a DB as well. So I had claude write up the DB_store so we can swap it out easily with dependency injection.

Claude also helped me flesh out this README file.



---

## Running Locally (JSON store)

```bash
go run .
```

Server starts on `:3333`. Loads mock data from `data/hotels.json`.

---

## Running with Docker

The `api` service always starts alongside `db` (depends_on for healthy ordering). Whether it uses the JSON store or PostgreSQL depends on `DATABASE_URL`.

### JSON store

```bash
docker compose up --build
```

`DATABASE_URL` not set → JSONStore. `db` starts but is unused.

API available at `http://localhost:3333`.

### PostgreSQL

#### 1. Start Postgres + API

```bash
DATABASE_URL=postgres://postgres:postgres@db:5432/hotels?sslmode=disable docker compose up --build
```

Or add `DATABASE_URL` to a `.env` file at the project root and run `docker compose up --build`.

#### 2. Seed the database

```bash
docker compose --profile seed run --rm seed
```

> Note: if you have a local Postgres on port 5432, use the docker seed command above to seed inside the docker network. Running `go run cmd/seed/main.go` locally will hit your local Postgres instead.

API available at `http://localhost:3333`.

---

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/hotels` | List hotels with optional filters |
| GET | `/hotels/{id}` | Get single hotel by ID |
| GET | `/hotels/{id}/rooms` | Get available rooms for a hotel |

### Filter params — `GET /hotels`

| Param | Example | Description |
|-------|---------|-------------|
| `city` | `Chicago` | Filter by city |
| `star_rating` | `4,5` | Comma-separated star ratings |
| `min_price` | `100` | Min room price per night |
| `max_price` | `300` | Max room price per night |
| `amenities` | `pool,spa` | Comma-separated required amenities |
| `min_date` | `2026-07-10` | Check-in date — when combined with `max_date`, all nights in range must be available (full-match) |
| `max_date` | `2026-07-12` | Check-out date — when combined with `min_date`, all nights in range must be available (full-match) |

### Filter params — `GET /hotels/{id}/rooms`

| Param | Example | Description |
|-------|---------|-------------|
| `check_in` | `2026-07-10` | Check-in date — when combined with `check_out`, only rooms available for all nights are returned |
| `check_out` | `2026-07-12` | Check-out date — when combined with `check_in`, only rooms available for all nights are returned |

### Example requests

```bash
# All Chicago hotels, 4-5 stars
curl "http://localhost:3333/hotels?city=Chicago&star_rating=4,5"

# Hotels with pool and spa under $400
curl "http://localhost:3333/hotels?amenities=pool,spa&max_price=400"

# Hotels with availability in date range
curl "http://localhost:3333/hotels?min_date=2026-07-10&max_date=2026-07-12"

# Single hotel
curl "http://localhost:3333/hotels/hotel-01"

# Available rooms for a hotel
curl "http://localhost:3333/hotels/hotel-01/rooms?check_in=2026-07-10&check_out=2026-07-12"
```

---

## Running Tests

```bash
# JSON store + handler tests (no database required)
go test ./...

# Include DB integration tests (requires PostgreSQL)
DATABASE_URL=postgres://postgres:postgres@localhost:5432/hotels?sslmode=disable go test ./...
```

DB tests run against a `hotels_test` database (auto-created). Production data is untouched.

---

## Project Structure

```
main.go                          # router wiring, store selection via DATABASE_URL
data/hotels.json                 # 40 mock hotels (Chicago, Austin, Miami, NYC, Seattle, London, Paris, Tokyo, Sydney, Rome)
internal/hotels/
  hotels.go                      # structs + HotelService interface
  json_store.go                  # JSONStore — loads from hotels.json (default)
  json_store_test.go             # table-driven unit tests for JSONStore
  db_store.go                    # DBStore — PostgreSQL via pgx v5
  db_store_test.go               # table-driven integration tests for DBStore
  handler.go                     # HTTP handlers
  handler_test.go                # handler tests using mock service
  migrations/
    000001_schema.up.sql         # hotels + rooms tables, indexes
    000001_schema.down.sql       # teardown
cmd/seed/main.go                 # seeds PostgreSQL from hotels.json
```

## Store selection

| Env var | Store used |
|---------|-----------|
| `DATABASE_URL` not set | JSONStore (mock data) |
| `DATABASE_URL=postgres://...` | DBStore (PostgreSQL) |

---
