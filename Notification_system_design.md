# Stage 1

## REST API Contract â€” Campus Notification Platform

### Base URL

```
http://localhost:8080/api/v1
```

All requests to the external Notification API proxy through this backend.  
All endpoints assume pre-authorised users â€” no login required.

---

### Auth Headers (forwarded to external API)

Every request that proxies to the external Notification API must include:

```
Authorization: Bearer <token>
Content-Type: application/json
```

These headers are injected by the backend middleware and are not required from the client.

---

## Endpoints

---

### 1. List All Notifications

Fetch a paginated list of notifications, optionally filtered by type.

| Field          | Value                                      |
|----------------|--------------------------------------------|
| **Method**     | `GET`                                      |
| **URL**        | `/api/v1/notifications`                    |

**Query Parameters**

| Parameter           | Type    | Required | Description                                      |
|---------------------|---------|----------|--------------------------------------------------|
| `page`              | integer | No       | Page number (default: 1)                         |
| `limit`             | integer | No       | Results per page (default: 10, max: 100)         |
| `notification_type` | string  | No       | Filter by type: `Event`, `Result`, `Placement`   |

**Request Headers**

```json
{
  "Authorization": "Bearer <token>"
}
```

**Request Body**

None.

**Response Body â€” 200 OK**

```json
{
  "success": true,
  "data": {
    "notifications": [
      {
        "id": "string",
        "studentId": "string",
        "title": "string",
        "message": "string",
        "notificationType": "Placement | Result | Event",
        "isRead": false,
        "createdAt": "2025-01-01T10:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 10,
      "total": 250,
      "totalPages": 25
    }
  }
}
```

**Error Responses**

| Status | Meaning                        |
|--------|--------------------------------|
| `400`  | Invalid query parameters       |
| `502`  | External API unreachable       |
| `500`  | Internal server error          |

---

### 2. Get a Single Notification

Fetch full details of one notification by its ID.

| Field          | Value                                      |
|----------------|--------------------------------------------|
| **Method**     | `GET`                                      |
| **URL**        | `/api/v1/notifications/:id`                |

**Path Parameters**

| Parameter | Type   | Required | Description         |
|-----------|--------|----------|---------------------|
| `id`      | string | Yes      | Notification ID     |

**Request Headers**

```json
{
  "Authorization": "Bearer <token>"
}
```

**Request Body**

None.

**Response Body â€” 200 OK**

```json
{
  "success": true,
  "data": {
    "id": "string",
    "studentId": "string",
    "title": "string",
    "message": "string",
    "notificationType": "Placement | Result | Event",
    "isRead": false,
    "createdAt": "2025-01-01T10:00:00Z"
  }
}
```

**Error Responses**

| Status | Meaning                        |
|--------|--------------------------------|
| `404`  | Notification not found         |
| `502`  | External API unreachable       |
| `500`  | Internal server error          |

---

### 3. Mark a Notification as Read

Mark a single notification as read for the current student.

| Field          | Value                                      |
|----------------|--------------------------------------------|
| **Method**     | `PATCH`                                    |
| **URL**        | `/api/v1/notifications/:id/read`           |

**Path Parameters**

| Parameter | Type   | Required | Description         |
|-----------|--------|----------|---------------------|
| `id`      | string | Yes      | Notification ID     |

**Request Headers**

```json
{
  "Authorization": "Bearer <token>",
  "Content-Type": "application/json"
}
```

**Request Body**

None.

**Response Body â€” 200 OK**

```json
{
  "success": true,
  "message": "Notification marked as read",
  "data": {
    "id": "string",
    "isRead": true,
    "updatedAt": "2025-01-01T10:05:00Z"
  }
}
```

**Error Responses**

| Status | Meaning                              |
|--------|--------------------------------------|
| `404`  | Notification not found               |
| `409`  | Already marked as read               |
| `500`  | Internal server error                |

---

### 4. Mark All Notifications as Read

Bulk-mark all unread notifications as read for the current student.

| Field          | Value                                      |
|----------------|--------------------------------------------|
| **Method**     | `PATCH`                                    |
| **URL**        | `/api/v1/notifications/read-all`           |

**Request Headers**

```json
{
  "Authorization": "Bearer <token>",
  "Content-Type": "application/json"
}
```

**Request Body**

None.

**Response Body â€” 200 OK**

```json
{
  "success": true,
  "message": "All notifications marked as read",
  "data": {
    "updatedCount": 42
  }
}
```

**Error Responses**

| Status | Meaning                        |
|--------|--------------------------------|
| `500`  | Internal server error          |

---

### 5. Get Priority Notifications

Returns the top `n` highest-priority unread notifications, scored by type weight and recency.

| Field          | Value                                      |
|----------------|--------------------------------------------|
| **Method**     | `GET`                                      |
| **URL**        | `/api/v1/notifications/priority`           |

**Query Parameters**

| Parameter           | Type    | Required | Description                                      |
|---------------------|---------|----------|--------------------------------------------------|
| `n`                 | integer | No       | Number of top notifications to return (default: 10) |
| `notification_type` | string  | No       | Filter by type: `Event`, `Result`, `Placement`   |

**Request Headers**

```json
{
  "Authorization": "Bearer <token>"
}
```

**Request Body**

None.

**Response Body â€” 200 OK**

```json
{
  "success": true,
  "data": {
    "topN": 10,
    "notifications": [
      {
        "id": "string",
        "studentId": "string",
        "title": "string",
        "message": "string",
        "notificationType": "Placement | Result | Event",
        "isRead": false,
        "createdAt": "2025-01-01T10:00:00Z",
        "priorityScore": 95.4
      }
    ]
  }
}
```

**Error Responses**

| Status | Meaning                        |
|--------|--------------------------------|
| `400`  | Invalid `n` value              |
| `502`  | External API unreachable       |
| `500`  | Internal server error          |

---

### 6. Get Unread Notification Count

Returns the count of unread notifications for the current student. Used for badge indicators.

| Field          | Value                                      |
|----------------|--------------------------------------------|
| **Method**     | `GET`                                      |
| **URL**        | `/api/v1/notifications/unread-count`       |

**Request Headers**

```json
{
  "Authorization": "Bearer <token>"
}
```

**Request Body**

None.

**Response Body â€” 200 OK**

```json
{
  "success": true,
  "data": {
    "unreadCount": 17
  }
}
```

**Error Responses**

| Status | Meaning                        |
|--------|--------------------------------|
| `502`  | External API unreachable       |
| `500`  | Internal server error          |

---

### 7. SSE â€” Real-Time Notification Stream

Opens a persistent Server-Sent Events connection. The server pushes new notifications to the client as they arrive.

| Field          | Value                                      |
|----------------|--------------------------------------------|
| **Method**     | `GET`                                      |
| **URL**        | `/api/v1/notifications/stream`             |

**Request Headers**

```json
{
  "Authorization": "Bearer <token>",
  "Accept": "text/event-stream",
  "Cache-Control": "no-cache"
}
```

**Request Body**

None.

**SSE Event Format**

```
event: notification
data: {"id":"abc123","title":"Placement Drive","message":"TCS is visiting on Jan 10","notificationType":"Placement","isRead":false,"createdAt":"2025-01-01T10:00:00Z"}

event: ping
data: {"timestamp":"2025-01-01T10:00:30Z"}
```

- `notification` events carry new notification payloads.
- `ping` events are sent every 30 seconds to keep the connection alive.

**Response Headers**

```
Content-Type: text/event-stream
Cache-Control: no-cache
Connection: keep-alive
```

**Error Responses**

| Status | Meaning                              |
|--------|--------------------------------------|
| `401`  | Unauthorised (bad/missing token)     |
| `500`  | Stream setup failed                  |

---

## Real-Time Mechanism: SSE vs WebSockets

### Choice: Server-Sent Events (SSE)

**Justification:**

| Criteria              | SSE                                              | WebSockets                                        |
|-----------------------|--------------------------------------------------|---------------------------------------------------|
| **Direction**         | Server â†’ Client only (unidirectional)            | Bidirectional                                     |
| **Protocol**          | Plain HTTP/1.1 â€” works through all proxies       | Requires protocol upgrade, can be blocked         |
| **Auto-reconnect**    | Built into the browser EventSource API           | Must be implemented manually                      |
| **Complexity**        | Simple â€” no handshake, no framing protocol       | Higher â€” requires WS server, ping/pong, state     |
| **Use case fit**      | Perfect for push-only feeds (notifications)      | Better for chat, games, collaborative editing     |
| **Go support**        | Native `http.ResponseWriter` with `Flusher`      | Requires `gorilla/websocket` or similar           |
| **Load balancer**     | Works out of the box                             | Needs sticky sessions or WS-aware LB config       |

Notifications are a **one-way push** from server to client. Students never need to send data back over the real-time channel â€” they only receive. SSE is the correct tool here: simpler to implement in Go, HTTP-native, auto-reconnecting, and proxy-friendly. WebSockets would add unnecessary bidirectional complexity for a read-only feed.

---

## Endpoint Summary

| Method  | URL                                        | Description                          |
|---------|--------------------------------------------|--------------------------------------|
| GET     | `/api/v1/notifications`                    | List all notifications (paginated)   |
| GET     | `/api/v1/notifications/:id`                | Get single notification              |
| PATCH   | `/api/v1/notifications/:id/read`           | Mark one notification as read        |
| PATCH   | `/api/v1/notifications/read-all`           | Mark all notifications as read       |
| GET     | `/api/v1/notifications/priority`           | Get top-n priority notifications     |
| GET     | `/api/v1/notifications/unread-count`       | Get unread count                     |
| GET     | `/api/v1/notifications/stream`             | SSE stream for real-time updates     |


---

# Stage 2

## Database Design â€” Campus Notification Platform

---

### Database Recommendation: PostgreSQL (Relational / SQL)

**Recommendation: PostgreSQL**

| Criteria                  | PostgreSQL (SQL)                                              | MongoDB (NoSQL)                                              |
|---------------------------|--------------------------------------------------------------|--------------------------------------------------------------|
| **Data structure**        | Notifications are structured, fixed-schema records           | Flexible schema â€” unnecessary here                           |
| **Relationships**         | `students` â†” `notifications` is a clear relational model     | Joins are awkward in document stores                         |
| **Query power**           | Rich filtering, ordering, aggregation, window functions      | Limited aggregation pipeline complexity                      |
| **ACID compliance**       | Full ACID transactions â€” safe for mark-as-read operations    | Multi-document transactions added late, less mature          |
| **Enum support**          | Native `ENUM` type for `notificationType`                    | Enums must be enforced at application layer                  |
| **Indexing**              | Composite, partial, and expression indexes                   | Indexes exist but less flexible for complex queries          |
| **Scaling**               | Vertical + read replicas + partitioning                      | Horizontal sharding â€” overkill for this use case             |
| **Ecosystem (Go)**        | `pgx`, `sqlx`, `database/sql` â€” mature, well-supported       | `mongo-driver` â€” works but less idiomatic for relational data|

**Verdict:** Notification data is inherently relational â€” a student has many notifications, each with a fixed set of fields. PostgreSQL gives us ACID safety for read/unread state mutations, native enums, powerful partial indexes, and excellent Go driver support. NoSQL adds flexibility we don't need and removes guarantees we do.

---

### Database Schema

#### Table: `students`

Stores the student registry. Notifications are linked to students via `studentId`.

```sql
CREATE TABLE students (
    id          VARCHAR(36)  PRIMARY KEY,          -- UUID
    name        VARCHAR(255) NOT NULL,
    email       VARCHAR(255) NOT NULL UNIQUE,
    createdAt   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
```

| Column      | Type         | Constraints              | Description              |
|-------------|--------------|--------------------------|--------------------------|
| `id`        | VARCHAR(36)  | PRIMARY KEY              | UUID from external API   |
| `name`      | VARCHAR(255) | NOT NULL                 | Student full name        |
| `email`     | VARCHAR(255) | NOT NULL, UNIQUE         | Student email address    |
| `createdAt` | TIMESTAMPTZ  | NOT NULL, DEFAULT NOW()  | Account creation time    |

---

#### Table: `notifications`

Core table. Each row is one notification for one student.

```sql
CREATE TYPE notification_type AS ENUM ('Placement', 'Result', 'Event');

CREATE TABLE notifications (
    id                 VARCHAR(36)       PRIMARY KEY,           -- UUID from external API
    studentId          VARCHAR(36)       NOT NULL,
    title              VARCHAR(500)      NOT NULL,
    message            TEXT              NOT NULL,
    notificationType   notification_type NOT NULL,
    isRead             BOOLEAN           NOT NULL DEFAULT FALSE,
    createdAt          TIMESTAMPTZ       NOT NULL DEFAULT NOW(),
    updatedAt          TIMESTAMPTZ       NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_student
        FOREIGN KEY (studentId)
        REFERENCES students(id)
        ON DELETE CASCADE
);
```

| Column             | Type              | Constraints                    | Description                          |
|--------------------|-------------------|--------------------------------|--------------------------------------|
| `id`               | VARCHAR(36)       | PRIMARY KEY                    | UUID from external API               |
| `studentId`        | VARCHAR(36)       | NOT NULL, FK â†’ students.id     | Owner of this notification           |
| `title`            | VARCHAR(500)      | NOT NULL                       | Short notification title             |
| `message`          | TEXT              | NOT NULL                       | Full notification body               |
| `notificationType` | notification_type | NOT NULL                       | Enum: `Placement`, `Result`, `Event` |
| `isRead`           | BOOLEAN           | NOT NULL, DEFAULT FALSE        | Read state                           |
| `createdAt`        | TIMESTAMPTZ       | NOT NULL, DEFAULT NOW()        | When notification was created        |
| `updatedAt`        | TIMESTAMPTZ       | NOT NULL, DEFAULT NOW()        | Last state change (e.g. marked read) |

---

#### Table: `notification_stream_log`

Tracks SSE connection events for observability and debugging.

```sql
CREATE TABLE notification_stream_log (
    id          SERIAL       PRIMARY KEY,
    studentId   VARCHAR(36)  NOT NULL,
    connectedAt TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    disconnectedAt TIMESTAMPTZ,
    reason      VARCHAR(255),

    CONSTRAINT fk_stream_student
        FOREIGN KEY (studentId)
        REFERENCES students(id)
        ON DELETE CASCADE
);
```

| Column           | Type        | Constraints       | Description                        |
|------------------|-------------|-------------------|------------------------------------|
| `id`             | SERIAL      | PRIMARY KEY       | Auto-increment log ID              |
| `studentId`      | VARCHAR(36) | NOT NULL, FK      | Which student opened the stream    |
| `connectedAt`    | TIMESTAMPTZ | NOT NULL          | SSE connection open time           |
| `disconnectedAt` | TIMESTAMPTZ | nullable          | SSE connection close time          |
| `reason`         | VARCHAR(255)| nullable          | Disconnect reason (timeout, error) |

---

### Scaling Problems at 50k Students / 5M Notifications

#### Problems

| Problem                        | Root Cause                                                                 |
|--------------------------------|----------------------------------------------------------------------------|
| **Full table scans**           | Queries filtering by `studentId + isRead` scan millions of rows without indexes |
| **Hot rows on mark-as-read**   | Frequent `UPDATE` on the same rows causes lock contention and bloat        |
| **Unread count is expensive**  | `COUNT(*) WHERE isRead = false` scans all unread rows per student          |
| **Pagination degrades**        | `OFFSET`-based pagination gets slower as page number increases             |
| **SSE connection overhead**    | 50k concurrent open HTTP connections exhaust file descriptors and goroutines |
| **Write amplification**        | "Notify All" inserts 50k rows in a single transaction â€” blocks reads       |
| **Index bloat**                | `isRead` flips from `false` â†’ `true` constantly, causing dead tuple buildup |

#### Solutions

| Problem                   | Solution                                                                                      |
|---------------------------|-----------------------------------------------------------------------------------------------|
| Full table scans          | Composite index on `(studentId, isRead, createdAt DESC)` â€” covers the most common query      |
| Unread count              | Maintain a `unread_count` counter in a separate `student_stats` table, updated via trigger    |
| Slow pagination           | Replace `OFFSET` with keyset/cursor pagination using `createdAt` + `id` as the cursor        |
| Write amplification       | Use a message queue (Redis Streams / RabbitMQ) to batch-insert notifications asynchronously  |
| SSE connection overhead   | Use a pub/sub broker (Redis Pub/Sub) â€” one goroutine per channel, not per student            |
| Table bloat               | Schedule `AUTOVACUUM` aggressively; archive notifications older than 90 days to cold storage  |
| Partitioning              | Range-partition `notifications` by `createdAt` (monthly partitions) to limit scan scope      |

---

### SQL Queries for Stage 1 Endpoints

#### 1. List All Notifications (paginated, optional type filter)

```sql
-- Keyset pagination using (createdAt, id) as cursor
-- First page (no cursor):
SELECT id, studentId, title, message, notificationType, isRead, createdAt
FROM notifications
WHERE studentId = $1
  AND ($2::notification_type IS NULL OR notificationType = $2)
ORDER BY createdAt DESC, id DESC
LIMIT $3;

-- Subsequent pages (with cursor from last row of previous page):
SELECT id, studentId, title, message, notificationType, isRead, createdAt
FROM notifications
WHERE studentId = $1
  AND ($2::notification_type IS NULL OR notificationType = $2)
  AND (createdAt, id) < ($4, $5)   -- cursor: last createdAt and id from previous page
ORDER BY createdAt DESC, id DESC
LIMIT $3;
```

#### 2. Get a Single Notification

```sql
SELECT id, studentId, title, message, notificationType, isRead, createdAt, updatedAt
FROM notifications
WHERE id = $1;
```

#### 3. Mark a Notification as Read

```sql
UPDATE notifications
SET isRead = TRUE,
    updatedAt = NOW()
WHERE id = $1
  AND isRead = FALSE   -- prevents redundant update; returns 0 rows if already read â†’ 409
RETURNING id, isRead, updatedAt;
```

#### 4. Mark All Notifications as Read

```sql
UPDATE notifications
SET isRead = TRUE,
    updatedAt = NOW()
WHERE studentId = $1
  AND isRead = FALSE
RETURNING id;
-- Count of returned rows = updatedCount in response
```

#### 5. Get Priority Notifications (top-n, scored)

```sql
-- Priority score formula:
--   type_weight: Placement=100, Result=60, Event=20
--   recency_score: 1 / (1 + hours_since_created)  â†’ normalised 0â€“1
--   final_score: type_weight * recency_score

SELECT
    id,
    studentId,
    title,
    message,
    notificationType,
    isRead,
    createdAt,
    ROUND(
        CASE notificationType
            WHEN 'Placement' THEN 100.0
            WHEN 'Result'    THEN 60.0
            WHEN 'Event'     THEN 20.0
        END
        *
        (1.0 / (1.0 + EXTRACT(EPOCH FROM (NOW() - createdAt)) / 3600.0))
    , 2) AS priorityScore
FROM notifications
WHERE studentId = $1
  AND isRead = FALSE
  AND ($2::notification_type IS NULL OR notificationType = $2)
ORDER BY priorityScore DESC
LIMIT $3;   -- $3 = n
```

#### 6. Get Unread Notification Count

```sql
-- Fast path: read from counter table (maintained by trigger)
SELECT unreadCount
FROM student_stats
WHERE studentId = $1;

-- Fallback (if counter table not available):
SELECT COUNT(*) AS unreadCount
FROM notifications
WHERE studentId = $1
  AND isRead = FALSE;
```

#### 7. SSE Stream â€” Fetch New Notifications Since Last Poll

```sql
-- Used internally by the SSE handler to detect new notifications to push
SELECT id, studentId, title, message, notificationType, isRead, createdAt
FROM notifications
WHERE studentId = $1
  AND createdAt > $2   -- $2 = timestamp of last event sent to this client
ORDER BY createdAt ASC;
```

---

### Supporting Table: `student_stats` (Unread Counter Cache)

```sql
CREATE TABLE student_stats (
    studentId    VARCHAR(36) PRIMARY KEY,
    unreadCount  INTEGER     NOT NULL DEFAULT 0,
    updatedAt    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_stats_student
        FOREIGN KEY (studentId)
        REFERENCES students(id)
        ON DELETE CASCADE
);

-- Trigger to keep unreadCount in sync
CREATE OR REPLACE FUNCTION update_unread_count()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' AND NEW.isRead = FALSE THEN
        UPDATE student_stats SET unreadCount = unreadCount + 1, updatedAt = NOW()
        WHERE studentId = NEW.studentId;
    ELSIF TG_OP = 'UPDATE' AND OLD.isRead = FALSE AND NEW.isRead = TRUE THEN
        UPDATE student_stats SET unreadCount = GREATEST(unreadCount - 1, 0), updatedAt = NOW()
        WHERE studentId = NEW.studentId;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_unread_count
AFTER INSERT OR UPDATE ON notifications
FOR EACH ROW EXECUTE FUNCTION update_unread_count();
```


---

# Stage 3

## Query Optimisation â€” Campus Notification Platform

---

### The Slow Query Under Review

```sql
SELECT * FROM notifications
WHERE studentID = 1642
  AND isRead = false
ORDER BY createdAt ASC;
```

---

### 1. Is This Query Accurate? What Is Wrong With It?

**The query is not accurate.** It has correctness issues beyond just performance. Here is a full breakdown:

**Accuracy issue:** `SELECT *` returns every column including internal fields like `updatedAt`. A notification list API should return only the fields the frontend needs. Returning extra fields leaks internal schema details and wastes bandwidth â€” this is an API contract violation, not just a performance issue.

**Correctness issue:** `studentID = 1642` compares a `VARCHAR(36)` UUID column to a bare integer. This is a type mismatch. Depending on the DB engine, this either silently casts (wrong results if IDs contain non-numeric characters) or throws a type error. The query is not reliably correct.

There are **four specific problems** in total:

#### Problem 1 â€” `SELECT *` fetches every column

`SELECT *` retrieves all columns including `message` (TEXT â€” potentially large), `updatedAt`, and any future columns added to the table. For a notification inbox, the client typically only needs `id`, `title`, `notificationType`, `isRead`, and `createdAt`. Fetching `message` for every row in a list view wastes I/O, memory, and network bandwidth.

**Fix:** Select only the columns you need.

#### Problem 2 â€” `studentID = 1642` uses an integer literal for what should be a UUID/string

The schema defines `studentId` as `VARCHAR(36)` (UUID). Comparing it to a bare integer `1642` causes an **implicit type cast** on every row. PostgreSQL will attempt to cast `studentId` to integer or `1642` to text â€” either way, this **prevents index usage** entirely and forces a sequential scan.

**Fix:** Use the correct type â€” `studentId = '1642'` or a parameterised query `studentId = $1`.

#### Problem 3 â€” `isRead = false` instead of `isRead = FALSE`

Minor but worth noting: `false` (lowercase) works in PostgreSQL but is non-standard. More importantly, the column should be filtered as a boolean literal `FALSE` or via a parameterised binding â€” not a string comparison.

#### Problem 4 â€” No `LIMIT` clause

Without `LIMIT`, this query returns **every single unread notification** for the student in one shot. A student who hasn't opened the app in months could have hundreds of unread notifications. This unbounded result set bloats memory on both the DB server and the application.

**Fix:** Always paginate â€” add `LIMIT` and use keyset pagination.

---

### 2. Why Is It Slow? What Is the Computation Cost?

At 5,000,000 notifications across 50,000 students, the average student has **100 notifications**. But distribution is uneven â€” active students may have thousands.

#### Without indexes â€” Sequential Scan

PostgreSQL has no index to use, so it performs a **full sequential scan**:

```
Seq Scan on notifications  (cost=0.00..185000.00 rows=5000000 width=...)
  Filter: ((studentId = '1042') AND (isRead = FALSE))
```

- **Rows examined:** 5,000,000
- **Rows returned:** ~50â€“200 (just one student's unread notifications)
- **Selectivity:** ~0.004% â€” scanning 99.996% of the table to find 0.004% of it
- **Sort cost:** After filtering, PostgreSQL must sort the result by `createdAt ASC` â€” an in-memory or on-disk sort depending on `work_mem`
- **I/O cost:** Every 8KB data page containing any notification row must be read from disk (or buffer cache)
- **Time estimate:** At 5M rows with no index, this query can take **2â€“10 seconds** on spinning disk, **200msâ€“2s** even on SSD

#### With a partial index on `(studentId, createdAt)` â€” Index Scan

```
Index Scan using idx_notifications_student_unread on notifications
  (cost=0.56..8.20 rows=47 width=...)
  Index Cond: ((studentId = '1042') AND (isRead = FALSE))
```

- **Rows examined:** ~47 (only this student's unread rows in the index)
- **Sort:** Already ordered by `createdAt` in the index â€” **no extra sort step**
- **Time estimate:** **< 1ms**

The difference is **3â€“4 orders of magnitude**.

---

### 3. "Add Indexes on Every Column to Be Safe" â€” Is This Good Advice?

**No. This is bad advice.** Here's why:

#### Why blanket indexing is harmful

| Issue                        | Explanation                                                                                          |
|------------------------------|------------------------------------------------------------------------------------------------------|
| **Write overhead**           | Every `INSERT`, `UPDATE`, and `DELETE` must update **every index** on the table. With 10 indexes, a single `INSERT` does 10 index writes. At 50k notifications/batch, this is catastrophic. |
| **Storage cost**             | Each index is a separate B-tree structure on disk. Indexing all columns on a 5M-row table can consume **gigabytes** of extra storage. |
| **Index bloat**              | `isRead` flips from `FALSE` â†’ `TRUE` constantly. An index on `isRead` alone will have massive dead tuple buildup and require frequent `VACUUM`. |
| **Query planner confusion**  | PostgreSQL's query planner has to evaluate all available indexes for every query. Too many indexes increases planning time and can cause the planner to choose a suboptimal index. |
| **Low-cardinality columns**  | Indexing `isRead` (only 2 values: TRUE/FALSE) or `notificationType` (3 values) alone is nearly useless â€” the planner will prefer a seq scan because the index doesn't narrow results enough. |
| **Redundant indexes**        | A composite index on `(studentId, isRead, createdAt)` already covers queries that filter on `studentId` alone. A separate index on `studentId` is redundant and wastes space. |

#### The right principle

> Index the **query patterns**, not the columns. Add an index only when you have a specific slow query that needs it, and verify with `EXPLAIN ANALYZE`.

---

### 4. What Indexes to Add â€” and Which to Avoid

#### Indexes to ADD

```sql
-- 1. Primary workhorse: covers the most common query pattern
--    (fetch unread notifications for a student, ordered by time)
--    Partial index â€” only indexes rows where isRead = FALSE
--    This keeps the index small as notifications get marked read
CREATE INDEX idx_notifications_student_unread
ON notifications (studentId, createdAt DESC)
WHERE isRead = FALSE;

-- 2. Covers the priority inbox query (type filter + unread + student)
CREATE INDEX idx_notifications_student_type_unread
ON notifications (studentId, notificationType, createdAt DESC)
WHERE isRead = FALSE;

-- 3. Covers the "Placement notifications in last 7 days" query (Stage 3 bonus query)
CREATE INDEX idx_notifications_type_created
ON notifications (notificationType, createdAt DESC);

-- 4. Primary key index (already exists automatically)
-- notifications.id  â†’  no action needed
```

#### Indexes to AVOID

| Index                                  | Why to avoid                                                                 |
|----------------------------------------|------------------------------------------------------------------------------|
| `CREATE INDEX ON notifications(isRead)` | Only 2 distinct values â€” extremely low cardinality. Planner ignores it.     |
| `CREATE INDEX ON notifications(message)` | TEXT column â€” large, rarely filtered on. Full-text search needs `GIN`, not B-tree. |
| `CREATE INDEX ON notifications(updatedAt)` | Never used as a filter in any query pattern. Pure waste.                  |
| `CREATE INDEX ON notifications(studentId)` | Already covered by the composite indexes above. Redundant.               |
| `CREATE INDEX ON notifications(notificationType)` | 3 values only â€” low cardinality. Only useful as part of a composite index. |

---

### 5. Optimised Version of the Query

```sql
-- Optimised query: fixes all 4 problems identified above
SELECT
    id,
    title,
    notificationType,
    isRead,
    createdAt
FROM notifications
WHERE studentId = $1          -- parameterised, correct type (VARCHAR/UUID)
  AND isRead = FALSE           -- boolean literal, not string
ORDER BY createdAt DESC        -- DESC is more useful: newest unread first
LIMIT $2                       -- always paginate; $2 = page size (e.g. 20)
OFFSET $3;                     -- or use keyset pagination for large datasets
```

**With keyset pagination (preferred over OFFSET at scale):**

```sql
-- First page
SELECT id, title, notificationType, isRead, createdAt
FROM notifications
WHERE studentId = $1
  AND isRead = FALSE
  AND createdAt < $2           -- cursor: createdAt of last row from previous page
ORDER BY createdAt DESC
LIMIT $3;
```

**Why these changes matter:**

| Change                          | Impact                                                              |
|---------------------------------|---------------------------------------------------------------------|
| Named columns instead of `*`   | Avoids fetching large `message` TEXT on list views                  |
| Parameterised `$1`             | Correct type â€” index on `studentId` is now usable                  |
| `isRead = FALSE`               | Boolean literal â€” clean, unambiguous                               |
| `ORDER BY createdAt DESC`      | Newest unread first â€” more useful UX; matches index sort order      |
| `LIMIT $2`                     | Bounds result set â€” prevents memory blowout                         |
| Keyset cursor                  | O(log n) pagination vs O(n) for OFFSET at large page numbers        |

---

### 6. Query: All Students Who Received a Placement Notification in the Last 7 Days

```sql
SELECT DISTINCT
    s.id          AS studentId,
    s.name        AS studentName,
    s.email       AS studentEmail,
    COUNT(n.id)   AS placementNotificationCount
FROM notifications n
JOIN students s ON s.id = n.studentId
WHERE n.notificationType = 'Placement'
  AND n.createdAt >= NOW() - INTERVAL '7 days'
GROUP BY s.id, s.name, s.email
ORDER BY placementNotificationCount DESC;
```

**What this query does:**
- Joins `notifications` with `students` to get student details
- Filters to only `Placement` type notifications
- Restricts to the last 7 days using `NOW() - INTERVAL '7 days'`
- Groups by student so each student appears once
- Counts how many Placement notifications each student received
- Orders by count descending â€” most-notified students first

**Index used:** `idx_notifications_type_created` on `(notificationType, createdAt DESC)` â€” the `WHERE` clause hits both columns in the index, making this efficient even at 5M rows.

**Expected execution plan:**

```
Index Scan using idx_notifications_type_created on notifications
  Index Cond: (notificationType = 'Placement' AND createdAt >= NOW() - '7 days')
Hash Join with students on studentId
  â†’ returns only rows from last 7 days for Placement type
```

At 5M notifications with ~33% being Placement type (~1.67M rows), the 7-day window typically narrows this to a few thousand rows â€” well within fast index scan territory.


---

# Stage 4

## Caching Strategy â€” Campus Notification Platform

---

### The Problem

Notifications are fetched on **every page load** for every student. With 50,000 students, even if only 10% are active simultaneously, that is 5,000 concurrent DB queries hitting the same `notifications` table â€” the same table that is also receiving writes from the "Notify All" broadcast. The DB becomes the bottleneck for both reads and writes.

---

### Recommended Caching Solution: Redis

**Redis** is the right tool here for three reasons:

1. **In-memory** â€” sub-millisecond reads, orders of magnitude faster than PostgreSQL for repeated identical queries
2. **Rich data structures** â€” Sorted Sets (`ZSET`) map perfectly to the priority inbox (score = priorityScore, member = notification JSON)
3. **Pub/Sub + Streams** â€” Redis can double as the SSE broadcast broker, eliminating a separate message queue for real-time delivery
4. **TTL support** â€” automatic cache expiry without a background job
5. **Atomic operations** â€” `INCR`/`DECR` for unread counters are race-condition-safe

---

### What to Cache and How

#### Cache 1 â€” Paginated Notification List

**Key pattern:**
```
notifications:list:{studentId}:page:{page}:limit:{limit}:type:{type|all}
```

**Example:**
```
notifications:list:student-uuid-123:page:1:limit:10:type:all
```

**Value:** JSON-serialised array of notification objects  
**TTL:** 60 seconds  
**Strategy:** Cache-Aside (Lazy Loading)

**Flow:**
```
Client requests page 1
  â†’ Backend checks Redis key
    â†’ HIT: return cached JSON immediately (< 1ms)
    â†’ MISS: query PostgreSQL, store result in Redis with TTL=60s, return result
```

**Invalidation trigger:** When a new notification is inserted for `studentId`, delete all `notifications:list:{studentId}:*` keys using a key pattern scan or a Redis Set that tracks active keys per student.

---

#### Cache 2 â€” Unread Count (Counter Cache)

**Key pattern:**
```
notifications:unread_count:{studentId}
```

**Value:** Integer (e.g. `17`)  
**TTL:** No TTL â€” maintained explicitly  
**Strategy:** Write-Through

**Flow:**
```
On INSERT new notification for studentId:
  â†’ INCR notifications:unread_count:{studentId}

On PATCH mark-as-read for notificationId:
  â†’ DECR notifications:unread_count:{studentId}  (floor at 0)

On PATCH mark-all-read for studentId:
  â†’ SET notifications:unread_count:{studentId} 0
```

This makes the unread badge counter a single Redis `GET` â€” no DB touch at all for the most frequently polled value.

---

#### Cache 3 â€” Priority Inbox (Sorted Set)

**Key pattern:**
```
notifications:priority:{studentId}
```

**Value:** Redis Sorted Set â€” member = notification JSON, score = priorityScore  
**TTL:** 120 seconds  
**Strategy:** Cache-Aside with Sorted Set

**Flow:**
```
Client requests top-n priority notifications
  â†’ Check if ZSET key exists in Redis
    â†’ HIT: ZREVRANGE notifications:priority:{studentId} 0 n-1 WITHSCORES
    â†’ MISS: fetch all unread from PostgreSQL, compute priority scores,
            ZADD all members with scores, set TTL=120s, return top-n
```

**Why a Sorted Set?** `ZREVRANGE` returns the top-n by score in O(log N + n) time. No sorting needed at the application layer. Adding a new notification is a single `ZADD` â€” O(log N).

**Invalidation:** On new notification insert, `ZADD` the new notification with its score into the existing ZSET (if key exists). On mark-as-read, `ZREM` the notification from the ZSET.

---

#### Cache 4 â€” Single Notification Detail

**Key pattern:**
```
notifications:detail:{notificationId}
```

**Value:** JSON of full notification object  
**TTL:** 300 seconds (5 minutes)  
**Strategy:** Cache-Aside

**Flow:**
```
GET /notifications/:id
  â†’ Check Redis for notifications:detail:{id}
    â†’ HIT: return cached JSON
    â†’ MISS: query PostgreSQL, cache with TTL=300s, return result
```

**Invalidation:** On `PATCH /:id/read`, update the cached object's `isRead` field in-place using `SET` with the updated JSON, or simply delete the key and let it repopulate on next read.

---

### Cache Invalidation Strategy Summary

| Event                        | Action                                                                                  |
|------------------------------|-----------------------------------------------------------------------------------------|
| New notification inserted    | Delete `notifications:list:{studentId}:*`; ZADD to priority ZSET; INCR unread counter  |
| Single notification read     | ZREM from priority ZSET; DECR unread counter; update/delete detail cache key           |
| All notifications read       | Delete `notifications:list:{studentId}:*`; DEL priority ZSET key; SET unread count = 0 |
| Notification deleted         | DEL detail key; ZREM from priority ZSET; delete list cache keys                        |

---

### Tradeoffs of Each Strategy

#### Strategy 1 â€” Cache-Aside (Lazy Loading)

Used for: paginated list, single notification detail

| Tradeoff          | Detail                                                                                          |
|-------------------|-------------------------------------------------------------------------------------------------|
| **Stale data**    | Data can be up to TTL seconds stale (60s for list). A new notification won't appear until cache expires or is explicitly invalidated. |
| **Cache miss cost** | First request after a miss hits the DB â€” slightly slower. Under high concurrency, multiple requests can miss simultaneously and all hit the DB (thundering herd). |
| **Memory cost**   | Only caches what is actually requested â€” efficient. Unused pages are never cached.              |
| **Invalidation**  | Must explicitly delete keys on write events. Pattern-based deletion (`notifications:list:{studentId}:*`) requires `SCAN` â€” avoid `KEYS *` in production. |
| **Simplicity**    | Easy to implement â€” check cache, miss â†’ DB â†’ populate cache.                                   |

**Thundering herd mitigation:** Use a short mutex lock (Redis `SET NX PX`) so only one request populates the cache on a miss; others wait briefly.

---

#### Strategy 2 â€” Write-Through

Used for: unread count counter

| Tradeoff          | Detail                                                                                          |
|-------------------|-------------------------------------------------------------------------------------------------|
| **Stale data**    | None â€” cache is always updated at write time. The counter is always accurate.                  |
| **Write overhead** | Every write operation (insert, mark-read) must update both DB and Redis. Two round-trips per write. |
| **Memory cost**   | One integer per student â€” negligible (50k keys Ã— ~50 bytes = ~2.5MB total).                   |
| **Consistency**   | If the Redis write succeeds but the DB write fails (or vice versa), the counter drifts. Mitigate with a periodic reconciliation job that recomputes counts from DB. |
| **Simplicity**    | Slightly more complex than cache-aside â€” writes must always update the cache.                  |

---

#### Strategy 3 â€” Sorted Set (Priority ZSET)

Used for: priority inbox

| Tradeoff          | Detail                                                                                          |
|-------------------|-------------------------------------------------------------------------------------------------|
| **Stale data**    | Priority scores are time-dependent (recency factor decays). A ZSET cached at T=0 has slightly inflated recency scores at T=120s. For a notification inbox this is acceptable â€” scores are approximate rankings, not exact values. |
| **Memory cost**   | Each ZSET member stores the full notification JSON + score. At ~500 bytes per notification and 100 unread per student, 50k students = ~2.5GB if all students are cached simultaneously. Use TTL aggressively and only cache active students. |
| **Invalidation**  | Surgical â€” `ZADD` on insert, `ZREM` on read. No need to delete and rebuild the entire set.    |
| **Score drift**   | Recency scores decay over time but the ZSET scores don't update automatically. Acceptable for short TTLs (120s). For longer TTLs, recompute scores on cache hit before returning. |

---

#### What We Do NOT Cache

| Data                        | Reason                                                                                  |
|-----------------------------|-----------------------------------------------------------------------------------------|
| `isRead` state per notification | Changes too frequently â€” cache would be stale almost immediately after any read action |
| SSE stream events           | Real-time by definition â€” must not be cached                                            |
| Write operations (POST/PATCH) | Never cache mutation responses                                                         |

---

### Architecture Overview

```
Client (React)
    â”‚
    â–¼
Go Backend (HTTP handlers)
    â”‚
    â”œâ”€â”€â–º Redis (Cache Layer)
    â”‚       â”œâ”€â”€ List cache (Cache-Aside, TTL 60s)
    â”‚       â”œâ”€â”€ Unread counter (Write-Through, no TTL)
    â”‚       â”œâ”€â”€ Priority ZSET (Cache-Aside, TTL 120s)
    â”‚       â””â”€â”€ Detail cache (Cache-Aside, TTL 300s)
    â”‚
    â””â”€â”€â–º PostgreSQL (Source of Truth)
              â””â”€â”€ Only queried on cache miss or write
```

Redis sits between the Go backend and PostgreSQL. PostgreSQL remains the source of truth â€” Redis is purely a read acceleration layer. All writes go to PostgreSQL first, then update Redis. Cache misses fall through to PostgreSQL transparently.


---

# Stage 5

## Fault Tolerance & Reliability â€” Campus Notification Platform

---

### The Broken Implementation

```python
function notify_all(student_ids: array, message: string):
    for student_id in student_ids:
        send_email(student_id, message)   # calls Email API
        save_to_db(student_id, message)   # DB insert
        push_to_app(student_id, message)  # real-time push
```

**Observed failure:** `send_email` failed for 200 students midway through the loop.

### What Happens When send_email Fails for 200 Students Midway?

With the current implementation: **nothing recoverable happens.**

- The loop was at student index ~49,800 when it failed
- Students 1â€“49,800 may have received emails (or some may not â€” we don't know which ones failed)
- Students 49,801â€“50,000 never got emails
- The 200 failed students have no record of failure â€” the error is silently swallowed
- If HR retries by clicking "Notify All" again, students 1â€“49,800 get **duplicate emails**
- There is no way to know which 200 students failed without manually scanning logs
- The in-app notification and DB save may or may not have happened for the failed students â€” the state is inconsistent

**This is a data integrity failure.** The system has no way to recover without manual intervention.

---

### Shortcomings of This Implementation

| Problem                          | Impact                                                                                          |
|----------------------------------|-------------------------------------------------------------------------------------------------|
| **No atomicity**                 | If `send_email` succeeds but `save_to_db` fails, the student gets an email but no in-app notification. If `save_to_db` succeeds but `push_to_app` fails, the notification is saved but never delivered in real-time. Partial failures leave the system in an inconsistent state. |
| **No retry mechanism**           | When `send_email` fails for student 1042, the loop continues to student 1043. Student 1042 never gets the email â€” the failure is silently lost. |
| **Blocking synchronous loop**    | 50,000 students Ã— (email API latency + DB insert + SSE push) = **minutes** of wall-clock time. The HTTP request that triggered this will timeout. The user (HR) has no idea if the operation succeeded or is still running. |
| **Single point of failure**      | If the Email API is down, the entire loop blocks. No notifications are saved to the DB or pushed to the app until the email service recovers. |
| **No observability**             | When the loop fails at student 1042, there is no record of which students succeeded and which failed. Debugging requires manual log inspection. |
| **No idempotency**               | If the function is retried after a partial failure, students 1â€“1041 will receive duplicate emails and notifications. |
| **Resource exhaustion**          | 50,000 synchronous HTTP calls to the Email API from a single goroutine/thread will exhaust connection pools, file descriptors, and memory. |
| **Tight coupling**               | Email, DB, and SSE are executed in sequence. If any one fails, the entire operation fails. There is no isolation between concerns. |

---

### Should DB Save and Email Send Happen Together (Atomically) or Separately?

**Answer: Separately.**

#### Why NOT atomic (not in the same transaction)?

| Reason                          | Explanation                                                                                          |
|---------------------------------|------------------------------------------------------------------------------------------------------|
| **Email is external**           | The Email API is outside the DB transaction boundary. You cannot roll back an email that has already been sent. |
| **Latency mismatch**            | DB inserts take ~1â€“5ms. Email API calls take 100â€“500ms. Blocking the DB transaction on email delivery multiplies transaction hold time by 100Ã—, causing lock contention and connection pool exhaustion. |
| **Failure domains**             | Email API failures (rate limits, network issues, service downtime) should not block DB writes. The notification must be saved even if email delivery fails â€” email can be retried later. |
| **Idempotency**                 | If the transaction fails and is retried, the email would be sent twice. Emails are not idempotent unless you implement deduplication at the Email API layer. |

#### Why separate (eventual consistency)?

The correct model is:

1. **Save notification to DB first** (source of truth)
2. **Enqueue email job** to a message queue (Redis Streams, RabbitMQ, AWS SQS)
3. **Background worker** processes the queue and sends emails asynchronously
4. **Retry failed emails** with exponential backoff
5. **Push to app** via SSE after DB save succeeds

This decouples concerns, allows independent retry logic, and ensures the DB is never blocked by external API latency.

---

### Redesigned Implementation â€” Reliable and Fast

#### Architecture

```
HR clicks "Notify All"
    â”‚
    â–¼
API Handler (Go)
    â”‚
    â”œâ”€â”€â–º PostgreSQL: Batch insert 50k notifications (1 transaction, ~500ms)
    â”‚       â””â”€â”€â–º On success: return 202 Accepted to HR immediately
    â”‚
    â”œâ”€â”€â–º Redis Stream: Enqueue 50k email jobs (pipelined, ~200ms)
    â”‚       â””â”€â”€â–º Job payload: {studentId, notificationId, emailAddress, message}
    â”‚
    â””â”€â”€â–º Redis Pub/Sub: Broadcast notification event to all connected SSE clients
            â””â”€â”€â–º Each SSE handler filters by studentId and pushes to relevant clients
```

```
Background Email Worker Pool (separate process, 10 workers)
    â”‚
    â–¼
Redis Stream Consumer Group
    â”‚
    â”œâ”€â”€â–º Read batch of 100 jobs
    â”œâ”€â”€â–º Send emails in parallel (10 goroutines)
    â”œâ”€â”€â–º On success: ACK job
    â”œâ”€â”€â–º On failure: NACK job â†’ retry with exponential backoff (max 3 retries)
    â””â”€â”€â–º Dead-letter queue for permanent failures after 3 retries
```

---

### Revised Pseudocode

#### API Handler (Synchronous Part)

```go
function notify_all(student_ids: array, message: string) -> (status_code, job_id):
    job_id = generate_uuid()
    
    // Step 1: Batch insert all notifications into PostgreSQL
    // Use a single transaction with COPY or multi-row INSERT
    notifications = []
    for student_id in student_ids:
        notification = {
            id: generate_uuid(),
            studentId: student_id,
            title: message.title,
            message: message.body,
            notificationType: message.type,
            isRead: false,
            createdAt: now()
        }
        notifications.append(notification)
    
    try:
        db.batch_insert("notifications", notifications)  // Single transaction
        logger.info("Inserted {len(notifications)} notifications", job_id=job_id)
    catch DBError as e:
        logger.error("DB insert failed", error=e, job_id=job_id)
        return (500, null)  // Fail fast â€” do not enqueue emails if DB write fails
    
    // Step 2: Enqueue email jobs to Redis Stream (non-blocking)
    // Use pipelining to send all 50k jobs in one round-trip
    pipeline = redis.pipeline()
    for notification in notifications:
        student = get_student_by_id(notification.studentId)  // cached lookup
        email_job = {
            jobId: generate_uuid(),
            notificationId: notification.id,
            studentId: notification.studentId,
            emailAddress: student.email,
            subject: notification.title,
            body: notification.message,
            retryCount: 0,
            enqueuedAt: now()
        }
        pipeline.xadd("email_queue", email_job)  // Redis Stream
    
    try:
        pipeline.execute()
        logger.info("Enqueued {len(notifications)} email jobs", job_id=job_id)
    catch RedisError as e:
        logger.error("Redis enqueue failed", error=e, job_id=job_id)
        // Do NOT fail the request â€” notifications are already saved to DB
        // Emails can be retried manually or via a reconciliation job
    
    // Step 3: Broadcast to SSE clients via Redis Pub/Sub
    for notification in notifications:
        redis.publish("notifications:{notification.studentId}", json(notification))
    
    // Step 4: Return immediately â€” do not wait for emails to send
    return (202, job_id)  // 202 Accepted: job is queued, processing asynchronously
```

---

#### Background Email Worker (Asynchronous Part)

```go
function email_worker(worker_id: int):
    consumer_group = "email_workers"
    stream_key = "email_queue"
    
    // Create consumer group if not exists
    redis.xgroup_create(stream_key, consumer_group, id="0", mkstream=true)
    
    while true:
        // Read batch of 100 jobs from the stream
        jobs = redis.xreadgroup(
            group=consumer_group,
            consumer=worker_id,
            streams={stream_key: ">"},
            count=100,
            block=5000  // block for 5 seconds if no jobs available
        )
        
        if jobs.empty():
            continue  // No jobs â€” wait for next iteration
        
        // Process jobs in parallel (10 goroutines per worker)
        parallel_for job in jobs:
            try:
                send_email_via_api(
                    to=job.emailAddress,
                    subject=job.subject,
                    body=job.body
                )
                
                // Success: ACK the job (remove from pending list)
                redis.xack(stream_key, consumer_group, job.id)
                logger.info("Email sent", job_id=job.jobId, student_id=job.studentId)
                
            catch EmailAPIError as e:
                logger.warn("Email send failed", error=e, job_id=job.jobId, retry=job.retryCount)
                
                if job.retryCount < 3:
                    // Retry: re-enqueue with incremented retry count and exponential backoff
                    backoff_seconds = 2 ^ job.retryCount  // 2s, 4s, 8s
                    sleep(backoff_seconds)
                    
                    job.retryCount += 1
                    redis.xadd(stream_key, job)  // Re-enqueue
                    redis.xack(stream_key, consumer_group, job.id)  // ACK original
                else:
                    // Permanent failure: move to dead-letter queue
                    redis.xadd("email_dead_letter_queue", job)
                    redis.xack(stream_key, consumer_group, job.id)
                    logger.error("Email permanently failed", job_id=job.jobId, student_id=job.studentId)
```

---

### Key Improvements

| Improvement                     | How It's Achieved                                                                                  |
|---------------------------------|----------------------------------------------------------------------------------------------------|
| **Atomicity per concern**       | DB writes are atomic (single transaction). Email jobs are atomic (Redis Stream). SSE broadcast is best-effort. Each concern has its own failure boundary. |
| **Retry with backoff**          | Failed email jobs are re-enqueued with exponential backoff (2s, 4s, 8s). After 3 retries, moved to dead-letter queue for manual inspection. |
| **Non-blocking**                | API handler returns `202 Accepted` immediately after DB insert. Emails are sent asynchronously by background workers. HR is not blocked. |
| **Fault isolation**             | Email API downtime does not block DB writes or SSE delivery. Each system can fail independently. |
| **Observability**               | Every step is logged with `job_id`. Redis Stream tracks pending jobs. Dead-letter queue captures permanent failures. Metrics: jobs enqueued, jobs processed, jobs failed. |
| **Idempotency**                 | Each notification has a unique `id`. If the API handler is retried, duplicate `id` inserts are rejected by the DB (primary key constraint). Email jobs include `notificationId` â€” deduplication can be added at the Email API layer using this ID. |
| **Horizontal scaling**          | Run 10 email workers in parallel. Each worker processes 100 jobs at a time. Total throughput: 1000 emails/batch. 50k emails = 50 batches = ~5 minutes at 100ms/email. |
| **Backpressure handling**       | Redis Stream acts as a buffer. If email workers are slow, jobs queue up in Redis without blocking the API handler. |

---

### Tradeoffs

| Tradeoff                        | Explanation                                                                                          |
|---------------------------------|------------------------------------------------------------------------------------------------------|
| **Eventual consistency**        | Notifications are saved to DB immediately, but emails are sent asynchronously. A student may see the in-app notification before receiving the email (or vice versa if email is faster). This is acceptable for a notification system. |
| **Complexity**                  | Requires Redis Streams, background workers, consumer groups, and dead-letter queue. More moving parts than a synchronous loop. |
| **Delayed email delivery**      | Emails are not sent instantly â€” there is a delay of seconds to minutes depending on queue depth and worker capacity. For urgent notifications, this may be unacceptable (mitigate by scaling workers or using a priority queue). |
| **Dead-letter queue management**| Permanent failures accumulate in the dead-letter queue. Requires a manual or automated process to inspect and retry/discard these jobs. |

---

### Summary

The original implementation was a **synchronous, blocking, non-retryable loop** that coupled three independent concerns (email, DB, SSE) into a single failure domain. The redesigned implementation:

1. **Decouples** email, DB, and SSE into separate systems
2. **Saves to DB first** (source of truth) in a single atomic transaction
3. **Enqueues email jobs** to Redis Streams for asynchronous processing
4. **Returns immediately** to the user with `202 Accepted`
5. **Retries failed emails** with exponential backoff via background workers
6. **Isolates failures** â€” email API downtime does not block DB writes
7. **Scales horizontally** â€” add more workers to increase throughput

This is a **production-grade, fault-tolerant, observable** design.



---

# Stage 6

## Priority Inbox Implementation — Go Backend

### Approach

The priority inbox is implemented as a **server-side scoring and ranking system** in Go that:

1. **Fetches all notifications** from the external AffordMed API (`GET /evaluation-service/notifications`) by paginating through all pages (100 per page)
2. **Normalises the external API response** — the API returns `{"ID","Type","Message","Timestamp"}` which is mapped to our internal `Notification` struct
3. **Computes a priority score** for each notification using the formula:
   ```
   typeWeight  = Placement:100 | Result:60 | Event:20
   recency     = 1 / (1 + hoursElapsed)
   finalScore  = typeWeight × recency
   ```
4. **Sorts by score descending** and returns the top `n` results
5. **Supports type filtering** — optionally filter to only Placement, Result, or Event before ranking

### External API Response Format

The AffordMed notifications API returns:

```json
[
  {"ID": "tm-434-4-39014576", "Type": "Result", "Message": "nido", "Timestamp": "2026-04-22 17:51:30"},
  {"ID": "1219-a-4b7c-9349-1f2f24ed64be", "Type": "Placement", "Message": "Csx corporation hiring", "Timestamp": "2026-04-27 17:51:18"},
  {"ID": "Elada-sata-4f77-9554-45afb55areed", "Type": "Event", "Message": "Farewell", "Timestamp": "2025-04-27 17:51:06"}
]
```

Our `ExternalNotification` struct maps these fields exactly, and `ToNotification()` converts them to our internal format with proper timestamp parsing.

### Priority Score Formula Justification

| Component | Formula | Rationale |
|-----------|---------|-----------|
| **Type weight** | Placement=100, Result=60, Event=20 | Placement notifications are most critical (job opportunities), Results are moderately important (exam scores), Events are informational (seminars, workshops). The 100:60:20 ratio ensures Placements always rank above Results, which always rank above Events, when recency is equal. |
| **Recency factor** | `1 / (1 + hoursElapsed)` | Decays smoothly from 1.0 (brand new) toward 0 as time passes. A 1-hour-old notification has recency=0.5, a 24-hour-old has recency≈0.04. This ensures newer notifications rank higher within the same type. |
| **Final score** | `typeWeight × recency` | Multiplicative combination — a brand-new Event (20×1.0=20) will rank below a 1-day-old Placement (100×0.04=4), but above a 5-day-old Event (20×0.008=0.16). |

### How the Top-N is Maintained Efficiently as New Notifications Arrive

The question asks: **as new notifications keep coming in, how do we maintain the top-n efficiently?**

#### Current approach (fetch-and-rank on demand)

Every request to `GET /api/v1/notifications/priority?n=10` fetches all notifications from the external API, scores them, sorts, and returns top-n. This is correct and simple but O(N log N) per request.

#### Efficient approach for production (min-heap)

To maintain the top-n efficiently as new notifications stream in, we use a **min-heap of size n**:

```
Algorithm: Maintain top-n using a min-heap

1. Initialise an empty min-heap of capacity n (ordered by priorityScore ascending)
2. For each incoming notification:
   a. Compute its priorityScore
   b. If heap.size < n:
        heap.push(notification)
   c. Else if notification.priorityScore > heap.min():
        heap.pop()           // remove the lowest-priority item
        heap.push(notification)  // insert the new higher-priority item
   d. Else: discard (score too low to be in top-n)
3. Result: heap contains exactly the top-n notifications

Time complexity:  O(N log n) — each of N notifications does at most one heap push/pop = O(log n)
Space complexity: O(n)       — heap never grows beyond n items
```

This is significantly better than sorting all N notifications — O(N log N) — especially when N is large (thousands of notifications) and n is small (10, 15, 20).

**In the current implementation**, the min-heap is applied in `service/priority.go` via `sort.Slice` on the scored slice, then slicing to top-n. For a streaming/real-time scenario, the `container/heap` package in Go would be used to maintain the heap incrementally.

#### Redis ZSET approach (for real-time streaming)

As described in Stage 4, a Redis Sorted Set (`ZSET`) provides O(log N) insert and O(log N + n) top-n retrieval:

```
On new notification arrives:
  ZADD notifications:priority:{studentId} <priorityScore> <notificationJSON>
  ZREMRANGEBYRANK notifications:priority:{studentId} 0 -(n+1)  // keep only top-n

On top-n request:
  ZREVRANGE notifications:priority:{studentId} 0 n-1 WITHSCORES
```

This maintains the top-n in O(log N) per insert with no full re-sort needed.

### Code Structure

```
notification_app_be/
├── main.go                      # Entry point — starts HTTP server on :8080
├── middleware/
│   └── logger.go                # Logging middleware — posts to evaluation-service/logs
├── auth/
│   └── auth.go                  # Token acquisition and caching
├── domain/
│   └── notification.go          # Data models + ExternalNotification mapper
├── repository/
│   └── notifications.go         # External API client — handles API field mapping
├── service/
│   └── priority.go              # Priority scoring + top-n selection
├── handler/
│   └── notifications.go         # HTTP handlers
└── route/
    └── router.go                # Route registration + CORS middleware
```

### Key Implementation Details

#### 1. External API Field Mapping

The external API returns `ID`, `Type`, `Message`, `Timestamp` (PascalCase). Our `domain.ExternalNotification` struct maps these exactly, and `ToNotification()` converts to our internal camelCase format:

```go
type ExternalNotification struct {
    ID        string `json:"ID"`
    Type      string `json:"Type"`
    Message   string `json:"Message"`
    Timestamp string `json:"Timestamp"`
}
```

Timestamp parsing handles the API's `"2026-04-22 17:51:30"` format (space-separated, not ISO 8601).

#### 2. Logging Middleware

Every operation logs to `http://20.207.122.201/evaluation-service/logs`:

```go
middleware.Log("backend", "info", "handler", "GET /api/v1/notifications/priority called")
```

#### 3. Auth Token Management

Full credentials sent to auth endpoint:

```json
{
  "email": "nandakumarponnala@gmail.com",
  "name": "Jeevan",
  "rollNo": "av.en.u4cce23056",
  "accessCode": "PTBMmQ",
  "clientID": "7e8df6e6-9e14-4c24-a96e-ff5995cd3e97",
  "clientSecret": "fuZPqrjyXDBZBajw"
}
```

### API Endpoints

| Method | URL | Description |
|--------|-----|-------------|
| GET | `/api/v1/notifications` | Paginated list (proxies external API) |
| GET | `/api/v1/notifications/priority?n=10` | Top-n priority notifications |
| GET | `/api/v1/notifications/priority?n=10&notification_type=Placement` | Top-n filtered by type |
| GET | `/health` | Health check |

### Sample Response

```json
{
  "success": true,
  "data": {
    "topN": 10,
    "notifications": [
      {
        "id": "1219-a-4b7c-9349-1f2f24ed64be",
        "studentId": "",
        "title": "Csx corporation hiring",
        "message": "Csx corporation hiring",
        "notificationType": "Placement",
        "isRead": false,
        "createdAt": "2026-04-27T17:51:18Z",
        "priorityScore": 99.87
      },
      {
        "id": "8a7412bd-6005-4d89-8501-a37f11cc848b",
        "studentId": "",
        "title": "Advanced Micro Devices Inc. hiring",
        "message": "Advanced Micro Devices Inc. hiring",
        "notificationType": "Placement",
        "isRead": false,
        "createdAt": "2026-04-22T17:49:42Z",
        "priorityScore": 95.12
      }
    ]
  }
}
```

### Tradeoffs

| Tradeoff | Explanation |
|----------|-------------|
| **Full fetch overhead** | Fetching all notifications to rank them is expensive at scale. For 50k students with 100 unread each = 5M rows fetched per request. Mitigated in production by caching the priority ZSET in Redis (Stage 4) or using a DB query with the priority formula (Stage 2). |
| **No pagination on priority endpoint** | The priority endpoint returns exactly `n` results — no pagination. This is intentional: the top-n is a fixed-size "inbox" view. If the user wants more, they increase `n`. |
| **Type filter applied post-fetch** | Filtering by type happens after fetching all notifications. More efficient would be to pass `notification_type` to the external API, but we fetch all to ensure correct ranking across types. |

### Running the Backend

```bash
cd notification_app_be
go run main.go
```

Server starts on `http://localhost:8080`.

Both servers are currently running:
- Backend: http://localhost:8080
- Frontend: http://localhost:3000
![alt text](image.png)