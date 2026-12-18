# RentSync — Smart Property Management Platform

Built for the **Snapdragon – Global Hackathon** in collaboration with **Propcare NW**.

RentSync connects property owners, property managers, and tenants in a single workspace featuring **Spatial Property Intelligence**—an interactive 3D procedural property twin linked directly to live unit occupancy, rent ledgers, maintenance tickets, and inspection health scores.

---

## Architecture

- **Frontend (`client/`):** React 19, Vite 8, Three.js (interactive 3D property twin with 2D floor-grid fallback), and a custom forest-green CSS design system.
- **Backend (`server/`):** Go 1.26 (`net/http`), layered `handler → service → repository → domain` architecture, bcrypt cost-12 password hashing, DB-backed revocable sessions, session-bound CSRF protection, and rate limiting.
- **Database:** MySQL 8.0 with sequential embedded SQL migrations (`server/internal/repository/migrations/001_*.sql` through `007_*.sql`).

---

## Local Setup Instructions

### 1. Prerequisites
- Go 1.26+
- Node.js 20+ & npm
- MySQL 8.0 running locally (with a `rent_sync` database created)

### 2. Configure Backend (`server/.env`)
Copy `server/.env.example` to `server/.env` and set your local MySQL DSN:

```env
APP_ENV=development
ADDR=:8080
MYSQL_DSN=rent_sync:your-password@tcp(127.0.0.1:3306)/rent_sync?charset=utf8mb4&parseTime=true&loc=UTC
FRONTEND_ORIGIN=http://localhost:5173
APP_URL=http://localhost:5173
COOKIE_SECURE=false
DEBUG_MODE=true
DEMO_MODE=true
TRUST_PROXY=false
MAILER_MODE=log
```

### 3. Seed Demo Data & Start API
```sh
cd server
go run ./cmd/seed
go run ./cmd/api
```

To reset only demo records back to a clean state without touching non-demo data:
```sh
go run ./cmd/seed --reset
```

### 4. Start Frontend
```sh
cd client
npm install
npm run dev
```

Open `http://localhost:5173`.

---

## Demo Credentials (Development Only)

When `DEMO_MODE=true` is set in `server/.env` (development only), the login page displays **Explore Rent-Sync** with one-click **Explore as Owner** and **Explore as Tenant** buttons.

| Role | Email | Password |
| :--- | :--- | :--- |
| **Owner (Propcare NW)** | `owner@rentsync.demo` | `DemoOwner2026!` |
| **Tenant (Willow Creek Unit 201)** | `tenant@rentsync.demo` | `DemoTenant2026!` |

---

## Key Features Implemented

- **Authentication & Security:** Registration (`OWNER` / `TENANT`), email verification (with `MAILER_MODE=log` in dev), password reset, revocable sessions, `HttpOnly` + `SameSite=Strict` cookies, and CSRF protection across `POST`/`PUT`/`PATCH`/`DELETE`.
- **Property & Unit Management:** Multi-floor property creation with auto-generated units, unit CRUD, occupancy tracking, and ownership validation.
- **Tenant & Lease Management:** Single-use hashed invitation codes, post-registration invitation redemption, unit assignment, and move-in/move-out lifecycle.
- **Maintenance Workflow:** Room/location-tagged issue submission, priority & status filtering, `OPEN → IN_PROGRESS → RESOLVED / CANCELLED` state machine, auditable history logs, and owner-tenant ticket messaging.
- **Rent & Payment Tracking:** Monthly rent charges, `DUE / PAID / OVERDUE / PARTIALLY_PAID` computation, receipt reference tracking (no card details stored).
- **Interactive 3D Property Twin:** Procedural Three.js building visualization with floor isolation, unit selection inspector, occupancy/rent & condition color modes, clickable spatial maintenance pins, quick ticket pinning, and a 2D floor-grid fallback.
- **Property Inspections:** Room-by-room condition checklists (`GOOD=100`, `FAIR=65`, `NEEDS_REPAIR=25`) with transparent health scoring, auto-created follow-up maintenance tickets, and 3D twin integration.
- **Role-Aware Dashboards & Notifications:** Real database-backed Owner & Tenant overviews and an in-app notification bell.

---

## API Overview (`/api/v1`)

- **Auth:** `/auth/csrf`, `/auth/register`, `/auth/login`, `/auth/logout`, `/auth/me`, `/auth/verify-email`, `/auth/resend-verification`, `/auth/forgot-password`, `/auth/reset-password`
- **Dashboard:** `GET /dashboard`
- **Properties & Units:** `GET/POST /properties`, `GET/PATCH/DELETE /properties/{propertyID}`, `POST /properties/{propertyID}/units`, `PATCH/DELETE /properties/{propertyID}/units/{unitID}`, `GET /properties/{propertyID}/twin`
- **Tenants & Leases:** `GET /tenants`, `POST /properties/{propertyID}/invitations`, `POST /invitations/redeem`, `POST /tenants/assign`, `PATCH /leases/{leaseID}`
- **Maintenance & Comments:** `GET/POST /maintenance`, `GET/PATCH /maintenance/{requestID}`, `GET/POST /maintenance/{requestID}/comments`
- **Payments:** `GET/POST /payments`, `PATCH /payments/{paymentID}`
- **Inspections:** `GET/POST /inspections`
- **Notifications:** `GET /notifications`, `PATCH /notifications/{notificationID}/read`, `POST /notifications/read-all`

---

## Known Limitations

- The 3D Property Twin renders a **procedural architectural representation** derived from property floors and unit counts rather than surveyed CAD/BIM `.glb` geometry.
- Payment tracking records verified rent receipts and references without processing live card/ACH bank transfers.
- Notifications poll every 30 seconds while the browser tab is active rather than using WebSockets.
