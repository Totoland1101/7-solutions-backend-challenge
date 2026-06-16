# Lottery Search System — Design Proposal

## 1. Problem Summary

- Dataset: 1 million 6-digit lottery tickets (000000–999999)
- Query: 6-character pattern with digits and `*` wildcards (e.g. `1****5`)
- Constraint: no two concurrent users may receive the same ticket from the same pattern

---

## 2. Proposed Architecture

```
Client → API Server → Redis Cluster
                    ↘ PostgreSQL (persistent record)
```

Two-store approach:
- **Redis** handles fast wildcard search and atomic ticket allocation.
- **PostgreSQL** persists the canonical list of available/sold tickets for durability.

---

## 3. Data Structure & Indexing Strategy

### 3.1 Inverted Index per (position, digit)

Pre-build 60 Redis Sets at startup (6 positions × 10 digits):

```
SADD idx:0:1  100000 123456 ...   # tickets where position 0 == '1'
SADD idx:1:2  020000 123456 ...   # tickets where position 1 == '2'
...
SADD idx:5:5  000005 100005 ...   # tickets where position 5 == '5'
```

Memory cost: each set holds at most 10% of 1M = ~100K members × 8 bytes ≈ 800 KB per set → 60 sets ≈ **48 MB** total (well within Redis capacity).

### 3.2 Available Ticket Pool

All unallocated tickets live in a single Redis Set:

```
SADD available 000000 000001 ... 999999   # 1M members ≈ 48 MB
```

### 3.3 Wildcard Pattern Matching

For pattern `1****5`:

1. Collect the fixed-position index keys: `idx:0:1` and `idx:5:5`
2. Compute intersection: `SINTERSTORE tmp:{uuid} idx:0:1 idx:5:5`
3. Intersect result with `available`: `SINTERSTORE candidates:{uuid} tmp:{uuid} available`
4. Atomically pop one ticket: `SPOP candidates:{uuid}`
5. Delete temp keys: `DEL tmp:{uuid} candidates:{uuid}`

All steps 2–5 run inside a **Lua script** so they execute atomically on Redis with no race conditions.

For a fully wildcard pattern `******` (match everything), the candidates set equals `available` — skip the intersection step and directly `SPOP available`.

### 3.4 Lua Script (Atomic Allocation)

```lua
local keys = KEYS          -- e.g. {"idx:0:1","idx:5:5","available"}
local tmp  = "tmp:"  .. ARGV[1]
local res  = "res:"  .. ARGV[1]

redis.call("SINTERSTORE", tmp, unpack(keys))
redis.call("SINTERSTORE", res, tmp, "available")
local ticket = redis.call("SPOP", res)
if ticket then
  redis.call("SREM", "available", ticket)
end
redis.call("DEL", tmp, res)
return ticket
```

`SPOP` is atomic — only one caller ever receives a given ticket.

---

## 4. Preventing Duplicate Simultaneous Selection

| Mechanism | How |
|---|---|
| Atomic Lua script | Redis executes the entire match-and-pop as a single operation; no two requests can pop the same ticket |
| `available` set as single source of truth | Once a ticket is `SPOP`-ed from `available`, it is gone; no reservation TTL needed |
| No application-level locking required | Redis single-threaded command processing eliminates race conditions |

When a ticket is popped, write it asynchronously to PostgreSQL (`allocated_tickets` table) for durability. If the user cancels within a grace period, return the ticket to `available` with a single `SADD`.

---

## 5. Performance Analysis

| Operation | Complexity | Notes |
|---|---|---|
| `SINTERSTORE` of k index keys | O(N × k) where N = smaller set size | k ≤ 6, N ≤ 100K → fast |
| `SPOP` | O(1) | Constant time |
| End-to-end latency | < 5 ms | Single round-trip to Redis with Lua |
| Throughput | ~50K–100K req/s | Standard Redis throughput |

For `1M` tickets with 6 fixed positions (worst case = full wildcard match of 1M), `SINTERSTORE` with `available` is O(1M) ≈ a few ms — still acceptable. For production at higher scale, partition tickets by prefix bucket to reduce set sizes.

---

## 6. Database / Storage Choice

### Primary: Redis (Cluster Mode)

**Why:**
- All operations are in-memory → sub-millisecond latency for 1M records.
- Native Set operations (`SINTERSTORE`, `SPOP`) map exactly to the problem.
- Lua scripts provide atomic multi-step allocation without external transactions.
- Redis Cluster scales horizontally if the dataset grows.

**Trade-off:** Data lives in RAM. Mitigated by Redis AOF/RDB persistence and the PostgreSQL durability layer.

### Secondary: PostgreSQL

**Why:** Durable record of which tickets are allocated to which user, for billing/audit. Not on the hot path.

Schema:
```sql
CREATE TABLE tickets (
  number     CHAR(6) PRIMARY KEY,
  status     TEXT NOT NULL DEFAULT 'available',  -- 'available' | 'allocated'
  user_id    BIGINT,
  allocated_at TIMESTAMPTZ
);
CREATE INDEX idx_tickets_status ON tickets (status);
```

PostgreSQL is not queried during allocation — only Redis is. PostgreSQL receives async writes after allocation completes.

---

## 7. Concurrency / Distribution Strategy Summary

1. All 1M available tickets are pre-loaded into Redis `available` Set on startup (idempotent).
2. Position/digit inverted indexes are pre-built once and updated only on ticket returns.
3. Every allocation request executes a single atomic Lua script — no locks, no queues, no compare-and-swap loops.
4. `SPOP` guarantees each ticket is delivered to exactly one caller.
5. On ticket return: `SADD available <ticket>` — O(1), no index rebuild needed.

---

## 8. Edge Cases

| Case | Handling |
|---|---|
| No matching tickets | Lua returns `nil`; API responds 404 |
| All tickets exhausted | `available` is empty; SPOP returns nil |
| Redis restart | Reload from PostgreSQL `status = 'available'` on startup |
| Very popular pattern | No starvation — each SPOP is atomic; first caller wins |
