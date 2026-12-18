# RentSync

**Smart Property Management Meets Spatial Property Intelligence**  
*Built for the Snapdragon – Global Hackathon in collaboration with Propcare NW.*

![RentSync Owner Overview](docs/screenshots/owner-overview.jpg)

---

## Why RentSync?

Property managers and landlords still run multi-million-rupee portfolios on scattered spreadsheets, WhatsApp threads, and disconnected rent trackers. When a tenant reports a leak, nobody can *see* where it is, how it affects the building's health, or how it ties to rent and inspections.

**RentSync brings every property, tenant, rupee, inspection, and repair into one calm, visual workspace—anchored by an interactive 3D Digital Twin and a living 2D city atmosphere.**

---

## What Makes RentSync Stand Out

### 1. Spatial Property Intelligence (Interactive 3D Building Twin)
Instead of burying managers in endless tables, RentSync turns every building into a **living architectural 3D model**:
- **Cinematic Launch & Exploded Floor View:** Watch floors separate smoothly in 3D to reveal every apartment's layout, occupancy, and health at a glance.
- **Instant Unit Inspector:** Click any apartment to see who lives there, monthly rent (`₹`), payment status, inspection score, and open repairs.
- **Live Spatial Issue Pins:** Maintenance requests appear directly on the affected room—click a pin to open the real ticket, or pin a new issue right in 3D.

| Interactive 3D Building Twin | Signature Exploded Floor View |
| :---: | :---: |
| ![3D Building Twin](docs/screenshots/3d-twin-exterior.jpg) | ![Exploded 3D View](docs/screenshots/3d-twin-exploded.jpg) |

---

### 2. Complete Property, Maintenance, Rent & Inspection Workflows
Every number in RentSync is live, reconciled, and role-protected:
- **Portfolio & Units:** Multi-floor buildings (**Willow Creek Residences**, **Oakwood Family Homes**) with live occupancy tracking and unit-level management.
- **Maintenance Triage:** Room-tagged repair requests (`OPEN → IN_PROGRESS → RESOLVED`) with full audit trails and owner-tenant messaging.
- **Rent & Payments:** Clear financial ledger (`PAID`, `DUE`, `OVERDUE`, `PARTIALLY_PAID`) with receipt references.
- **Property Inspections:** Room-by-room condition checklists with automated health scoring (`GOOD`, `FAIR`, `NEEDS_REPAIR`) synced directly to the 3D twin.

| Properties Portfolio | Maintenance Triage |
| :---: | :---: |
| ![Properties Portfolio](docs/screenshots/properties-portfolio.jpg) | ![Maintenance Triage](docs/screenshots/maintenance-workflow.jpg) |

| Rent & Payments Ledger | Property Inspections |
| :---: | :---: |
| ![Rent and Payments](docs/screenshots/rent-payments.jpg) | ![Property Inspections](docs/screenshots/inspections.jpg) |

---

### 3. Dedicated Tenant Portal
Tenants get a focused, private portal to view their home, check upcoming rent statements, report maintenance issues by exact room, and track real-time repair progress.

![RentSync Tenant Portal](docs/screenshots/tenant-portal.jpg)

---

### 4. Zero-Friction Judge Experience
No sign-up wall. On the login screen, click **Explore as Owner** or **Explore as Tenant** to step straight into a realistic, pre-populated portfolio featuring **Willow Creek Residences** (3 floors, 12 units) and **Oakwood Family Homes**.

---

## One-Command Launch (Docker + Nginx)

```bash
docker compose up -d --build
```

Then open **`http://localhost`** in your browser and click **Explore as Owner** or **Explore as Tenant**.

*(Automated CI/CD deployment is ready out of the box via `Jenkinsfile`, `docker-compose.yml`, and `nginx/default.conf`.)*

---

## Complete Platform Capabilities

### Portfolio & Property Management
- **Multi-Property Portfolio:** Create, view, edit, and manage residential apartments, townhouses, and mixed-use buildings with live occupancy percentages and expected monthly rent rolls.
- **Floor & Unit Architecture:** Configure building floors and auto-generate units or manage individual units (`bedrooms`, `bathrooms`, `monthly rent`, and `VACANT` / `OCCUPIED` / `MAINTENANCE` status).
- **Safe Relationship Integrity:** Prevents accidental deletion of occupied buildings or units with active leases.

### Tenant & Lease Lifecycle
- **Single-Use Invitation Codes:** Owners generate expiring, single-use invitation codes for any property; tenants can join during sign-up or redeem a code later from **My Rental**.
- **Unit Assignment & Leases:** Assign tenants to vacant units with lease start/end dates, monthly rent, and `PENDING_MOVE_IN` / `ACTIVE` / `MOVED_OUT` tracking.
- **Strict Tenant Privacy:** Tenants only ever see their own assigned property, lease, statements, and maintenance tickets.

### Maintenance & Communication
- **Room-Level Issue Reporting:** Submit requests pinpointed to exact units and rooms (`Kitchen`, `Bathroom`, `Bedroom`, `Living Room`, `HVAC / Utility`, `Exterior / Common`) with categories and priorities (`LOW`, `MEDIUM`, `HIGH`, `URGENT`).
- **Auditable Triage Workflow:** Track every status transition (`OPEN → IN_PROGRESS → RESOLVED / CANCELLED`), assign contractors/teams, record internal manager notes, and chat directly between owner and tenant on each ticket.
- **Real-Time In-App Notifications:** Automatic alerts for new maintenance issues, status updates, payment receipts, and messages, with unread counts and one-click mark-all-read.

### Rent & Financial Tracking
- **Monthly Rent Ledger:** Generate monthly charges per active lease and track `PAID`, `DUE`, `OVERDUE`, and `PARTIALLY_PAID` balances in `₹` (INR).
- **Verified Receipt Logging:** Record payments with method (`UPI`, `NEFT`, `BANK_TRANSFER`, `CHECK`, `CASH`) and reference codes without ever storing sensitive card or bank credentials.
- **Reconciled Portfolio KPIs:** Dashboard totals for expected rent, collected rent, outstanding balance, and overdue amounts reconcile directly with underlying ledger records.

### Property Inspections & Health Scoring
- **Room-by-Room Checklists:** Score individual rooms (`GOOD`, `FAIR`, `NEEDS_REPAIR`) with defect notes.
- **Transparent Health Score:** Automatically calculates a `0–100` property health score (`GOOD = 100`, `FAIR = 65`, `NEEDS_REPAIR = 25`) and can auto-create follow-up maintenance tickets for any detected defects.
- **3D Twin Sync:** Latest inspection ratings update unit condition indicators inside the 3D Property Twin automatically.

### Spatial Property Intelligence (3D Twin & Living 2D City)
- **Cinematic 3D Architectural Twin:** Interactive building model with travertine, glass curtain walls, balconies, entrance canopy, landscaping, and 4-zone apartment interiors.
- **Signature Exploded View & Camera Presets:** Smooth staggered vertical floor separation, floor isolation, interior cutaway, double-click unit zoom, and `Aerial` / `Isometric` / `Front` / `Side` / `Top` / `Reset` views—plus a 2D Floor Grid fallback for every device.
- **Interactive 2D Living City Background:** Elevated isometric neighborhood with cursor parallax, clickable buildings, swaying park trees, and animated traffic that stays cleanly behind all cards for effortless readability.

### Enterprise-Grade Security & Automated Delivery
- **Zero-Trust Auth & Isolation:** Encrypted passwords, revocable database-backed sessions, strict `HttpOnly` cookies, CSRF protection on every state-changing action, and server-side ownership checks on every endpoint.
- **Production-Ready DevOps:** Containerized Go API, React + Nginx web server, MySQL 8.0, and a declarative `Jenkinsfile` pipeline for automated testing, building, and deployment.

