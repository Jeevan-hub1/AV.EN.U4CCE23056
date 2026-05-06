# Campus Notification Platform — AffordMed Evaluation

**Student:** Jeevan (AV.EN.U4CCE23056)  
**GitHub:** [Jeevan-hub1](https://github.com/Jeevan-hub1)

---

## Project Overview

A full-stack campus notification platform for students to receive real-time updates about **Placements**, **Results**, and **Events**.

### Tech Stack

- **Backend:** Go (Golang)
- **Frontend:** Next.js 14 + React + TypeScript + Material UI
- **External API:** AffordMed Evaluation Service
- **Logging:** Custom middleware posting to evaluation service

---

## Project Structure

```
.
├── Notification_system_design.md   # Stages 1-6 design documentation
├── notification_app_be/             # Go backend (Stage 6)
│   ├── main.go
│   ├── middleware/logger.go
│   ├── auth/auth.go
│   ├── domain/notification.go
│   ├── service/priority.go
│   ├── repository/notifications.go
│   ├── handler/notifications.go
│   └── route/router.go
└── Notification_app_fe/             # Next.js frontend (Stage 7)
    ├── src/
    │   ├── components/
    │   ├── lib/
    │   ├── pages/
    │   └── theme/
    └── package.json
```

---

## Stage Completion Status

| Stage | Type | Status | Deliverable |
|-------|------|--------|-------------|
| 1 | Design | ✅ Complete | REST API contract + SSE justification |
| 2 | Design | ✅ Complete | PostgreSQL schema + scaling solutions |
| 3 | Design | ✅ Complete | Query optimization + indexing strategy |
| 4 | Design | ✅ Complete | Redis caching strategy |
| 5 | Pseudocode | ✅ Complete | Fault-tolerant notify_all redesign |
| 6 | Code | ✅ Complete | Go backend with priority inbox logic |
| 7 | Code | ✅ Complete | Next.js frontend with 2 pages |

---

## Running the Project

### Prerequisites

- **Go 1.21+** (for backend)
- **Node.js 18+** (for frontend)

### 1. Start the Backend

```bash
cd notification_app_be
go run main.go
```

Backend runs on **http://localhost:8080**

### 2. Start the Frontend

```bash
cd Notification_app_fe
npm install
npm run dev
```

Frontend runs on **http://localhost:3000**

---

## API Endpoints

### Backend (Go)

| Method | URL | Description |
|--------|-----|-------------|
| GET | `/api/v1/notifications` | Paginated list of notifications |
| GET | `/api/v1/notifications/priority` | Top-n priority-ranked notifications |
| GET | `/health` | Health check |

### Frontend Pages

| URL | Page | Description |
|-----|------|-------------|
| `/` | All Notifications | Paginated list with read/unread distinction |
| `/priority` | Priority Inbox | Top-n notifications ranked by priority score |

---

## Priority Scoring Formula

```
typeWeight  = Placement: 100 | Result: 60 | Event: 20
recency     = 1 / (1 + hoursElapsed)
finalScore  = typeWeight × recency
```

A brand-new Placement notification scores ~100.  
A 24-hour-old Event notification scores ~0.8.

---

## Credentials

**Registered with AffordMed Evaluation Service:**

- **clientID:** `7e8df6e6-9e14-4c24-a96e-ff5995cd3e97`
- **clientSecret:** `fuZPqrjyXDBZBajw`
- **Access Code:** `PTBMmQ`

---

## Key Features

### Backend (Go)

- ✅ Logging middleware posting to evaluation service
- ✅ Token caching with auto-refresh
- ✅ Priority scoring algorithm (type weight × recency)
- ✅ Full pagination support for external API
- ✅ CORS enabled for localhost:3000
- ✅ Robust error handling

### Frontend (Next.js + Material UI)

- ✅ Responsive design (mobile + desktop)
- ✅ Two pages: All Notifications + Priority Inbox
- ✅ Read/unread visual distinction
- ✅ Type filtering (Placement, Result, Event)
- ✅ Configurable pagination (5, 10, 20, 50 per page)
- ✅ Configurable top-n (5, 10, 15, 20, 25, 50)
- ✅ Priority score display with ranking badges
- ✅ Loading skeletons + error handling
- ✅ Logging middleware for all API calls

---

## Design Documentation

All design stages (1-6) are documented in **`Notification_system_design.md`** with:

- REST API contract
- Database schema (PostgreSQL)
- Query optimization analysis
- Redis caching strategy
- Fault-tolerant pseudocode
- Priority inbox implementation approach

---

## Testing

### Backend

```bash
# Health check
curl http://localhost:8080/health

# Get all notifications (page 1, limit 10)
curl "http://localhost:8080/api/v1/notifications?page=1&limit=10"

# Get top 15 priority notifications
curl "http://localhost:8080/api/v1/notifications/priority?n=15"

# Filter by type
curl "http://localhost:8080/api/v1/notifications/priority?n=10&notification_type=Placement"
```

### Frontend

1. Open http://localhost:3000
2. Navigate between "All Notifications" and "Priority Inbox"
3. Test filters, pagination, and responsive layout

---

## Screenshots & Video

**Required for Stage 7:**

- [ ] Screenshots of both pages (desktop + mobile)
- [ ] Video recording showing full functionality

---

## Notes

- No authentication required (all users pre-authorized per spec)
- External API: `http://20.207.122.201/evaluation-service/notifications`
- Logging endpoint: `http://20.207.122.201/evaluation-service/logs`
- All code uses the custom logging middleware (no console.log)

---

## Author

**Jeevan**  
Roll No: AV.EN.U4CCE23056  
Email: nandakumarponnala@gmail.com  
GitHub: [@Jeevan-hub1](https://github.com/Jeevan-hub1)
