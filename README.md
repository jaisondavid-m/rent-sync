# RentSync

**Smart Property Management Meets Spatial & Edge-AI Property Intelligence**  
*Built for the Snapdragon – Global Hackathon in collaboration with Propcare NW.*

**[Live Demo: https://json.hackclub.app](https://json.hackclub.app)** — Click **Explore as Owner**, **Explore as Tenant**, or **Explore as Contractor** (no sign-up required).

![RentSync Owner Overview](docs/screenshots/owner-overview.jpg)

---

## The Real-World Gap — And How RentSync Solves It

Property management firms like **Propcare NW** and independent landlords lose time, money, and asset value every day because operational tools are disconnected from physical reality:

| The Industry Gap Today | How RentSync Solves It | Measurable Business Impact |
| :--- | :--- | :--- |
| **Flat, Blind Spreadsheets:** Managers see row IDs like `Unit 201` with zero spatial context of *where* leaks, vacancies, or recurring defects cluster. | **Interactive 3D Property Twin:** Every building renders as an interactive 3D architectural model with floor explosion, unit inspector, and room-level issue pins. | Instant portfolio situational awareness in seconds instead of digging through folders. |
| **Vague Tenant Complaints:** Tenants send blurry WhatsApp photos with no severity triage, room history, or contractor routing—causing wasted site visits. | **On-Device AI Property Inspector:** Runs client-side computer vision (`WebGPU` / `WASM`, Snapdragon NPU-ready via Qualcomm AI Hub) to detect defects, overlay bounding boxes, pull unit history, and pin confirmed tickets into 3D. | Faster triage, zero external vision-API cost, and automatic recurrence detection. |
| **Opaque Repair Costs & Unverified Work:** Landlords pay arbitrary repair bills with no quote comparison or proof that the repair actually happened. | **Contractor & Vendor Intelligence:** Dedicated Contractor Hub with competing quote comparison, owner expense approval, before/after photo proof, and verified completion tracking. | Eliminates unverified billing and holds contractors accountable to a 5-step audit trail. |
| **Disconnected Rent, Leases & Inspections:** Rent ledgers, room inspections, and maintenance live in separate apps that never reconcile. | **Unified Operational Core:** Every property, lease, `₹` rent statement, inspection health score, and notification is transactionally linked and role-isolated. | Single source of truth for Owners, Tenants, and Contractors. |

---

## Flagship Differentiators

### 1. On-Device AI Property Inspector (Edge Vision → 3D Twin)
Tenants and owners upload a defect photo directly in the browser—no cloud LLM vision dependency, no fabricated scores:
- **Real On-Device Inference:** Powered by **ONNX Runtime Web** (`WebGPU` acceleration with `WASM` CPU fallback, running in ~`192 ms` on WebGPU in production) with a reproducible **Qualcomm AI Hub** (`ai-inference/qualcomm_ai_hub_export.py`) INT8 compilation pipeline for **Snapdragon NPU**.
- **Honest Confidence & Historical Context:** Displays bounding boxes, active runtime & measured latency, flags `< 65%` detections for manual review, and enriches the report with real unit/room maintenance & inspection history before creating a ticket.

![RentSync AI Property Inspector](docs/screenshots/ai-property-inspector.jpg)

---

### 2. Spatial Property Intelligence (Interactive 3D Building Twin)
RentSync turns every property into a **living architectural 3D model** connected to live database records:
- **Cinematic Launch & Signature Exploded View:** Smoothly separate floors in 3D to inspect every apartment's occupancy, rent status, and health score (`0–100`).
- **Live Spatial Issue Pins & AI Halos:** Maintenance tickets appear directly on the affected room (`Kitchen`, `Bathroom`, `Bedroom`, `Living Room`, `HVAC / Utility`, `Exterior / Common`). AI-inspected issues carry a distinct cyan halo showing the original defect photo, confidence, and recommended action.

| Interactive 3D Building Twin | Signature Exploded Floor View |
| :---: | :---: |
| ![3D Building Twin](docs/screenshots/3d-twin-exterior.jpg) | ![Exploded 3D View](docs/screenshots/3d-twin-exploded.jpg) |

---

### 3. Contractor & Vendor Intelligence (Report → Quote → Approval → Repair → Verified)
A complete accountability loop between property owners and maintenance vendors:
- **Dedicated Contractor Hub:** Contractors track assigned jobs, verified completion rate, and average approved quotation.
- **5-Step Maintenance Lifecycle:** Every ticket displays live progress (`1. Report → 2. Quotation → 3. Approval → 4. Repair → 5. Verified`), competing repair quotes, before/after photo proof, and owner verification.

| Contractor Hub & Performance | 5-Step Quote & Repair Lifecycle |
| :---: | :---: |
| ![Contractor Hub](docs/screenshots/contractor-hub.jpg) | ![Contractor Quotation Lifecycle](docs/screenshots/contractor-quotation-lifecycle.jpg) |

![Contractor Work Orders & Search](docs/screenshots/contractor-work-orders.jpg)

---

### 4. End-to-End Portfolio, Rent & Inspection Operations
Every metric on the Owner and Tenant dashboards reconciles directly with live MySQL records:

| Properties Portfolio | Maintenance Triage |
| :---: | :---: |
| ![Properties Portfolio](docs/screenshots/properties-portfolio.jpg) | ![Maintenance Triage](docs/screenshots/maintenance-workflow.jpg) |

| Rent & Payments Ledger | Property Inspections |
| :---: | :---: |
| ![Rent and Payments](docs/screenshots/rent-payments.jpg) | ![Property Inspections](docs/screenshots/inspections.jpg) |

---

### 5. Dedicated Tenant Portal
Tenants get a private, focused workspace to view their lease, check upcoming `₹` rent statements, run AI defect inspections, and track repairs in real time.

![RentSync Tenant Portal](docs/screenshots/tenant-portal.jpg)

---

## Zero-Friction Judge Walkthrough (30 Seconds)

1. Open **[https://json.hackclub.app](https://json.hackclub.app)** (or `http://localhost` locally).
2. Click **Explore as Owner** to see **Willow Creek Residences** (3 floors, 12 units), **Oakwood Family Homes** (4 units), live rent collection (`₹`), competing contractor quotes, and the **3D Twin**.
3. Click **Explore as Tenant** to test **AI Inspector** with a defect photo, see real on-device bounding boxes + unit history, and confirm a ticket onto the 3D Twin.
4. Click **Explore as Contractor** to step into **Apex Plumbing & MEP**'s Contractor Hub, inspect work orders, and submit a repair quotation.

---

## One-Command Launch (Docker + Nginx)

```bash
docker compose up -d --build
docker compose exec api rentsync-seed
```

Then open **`http://localhost`** in your browser.  
*(Automated CI/CD deployment is ready out of the box via `Jenkinsfile`, `docker-compose.yml`, and `nginx/default.conf`.)*

---

## Complete Platform Capabilities

### Portfolio & Property Management
- **Multi-Property Portfolio:** Create, view, edit, and manage residential apartments, townhouses, and mixed-use buildings with live occupancy percentages and expected monthly rent rolls.
- **Floor & Unit Architecture:** Configure building floors and auto-generate units or manage individual units (`bedrooms`, `bathrooms`, `monthly rent`, and `VACANT` / `OCCUPIED` / `MAINTENANCE` status).
- **Safe Relationship Integrity:** Prevents accidental deletion of occupied buildings or units with active leases (protected by accessible confirmation dialogs).

### Tenant & Lease Lifecycle
- **Single-Use Invitation Codes:** Owners generate expiring, single-use invitation codes for any property; tenants can join during sign-up or redeem a code later from **My Rental**.
- **Unit Assignment & Leases:** Assign tenants to vacant units with lease start/end dates, monthly rent, and `PENDING_MOVE_IN` / `ACTIVE` / `MOVED_OUT` tracking.
- **Strict Tenant Privacy:** Tenants only ever see their own assigned property, lease, statements, and maintenance tickets.

### AI Property Inspector & Edge Vision
- **Defect Detection & Bounding Boxes:** Client-side `onnxruntime-web` inference (`WebGPU` / `WASM`) with bounding-box overlays, severity estimates, and confidence percentages.
- **Deterministic Property Context:** Automatically surfaces prior tickets and room condition scores from the database without inventing facts.
- **Owner Review & 3D Sync:** Owners can approve or reject AI findings from the Dashboard or AI Inspector tab, and confirmed tickets appear immediately in the 3D Digital Twin.

### Contractor, Maintenance & Communication
- **Room-Level Issue Reporting:** Submit requests pinpointed to exact units and rooms (`Kitchen`, `Bathroom`, `Bedroom`, `Living Room`, `HVAC / Utility`, `Exterior / Common`) with categories and priorities (`LOW`, `MEDIUM`, `HIGH`, `URGENT`).
- **Quotations & Expense Approval:** Contractors submit quotes (`amount`, `estimated days`, `scope`); owners compare quotes, approve/reject, and verify completed repairs with before/after photos.
- **Real-Time In-App Notifications & Instant Search:** Automatic alerts for new maintenance issues, contractor assignments, quote decisions, payment receipts, and ticket comments, plus live search and auto-scroll focus across tables.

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
- **Zero-Trust Auth & Isolation:** Bcrypt password hashing, revocable database-backed sessions, strict `HttpOnly` cookies, CSRF protection on every state-changing action, and server-side ownership checks on every endpoint.
- **Production-Ready DevOps:** Containerized Go API, React + Nginx web server, MySQL 8.0, and a declarative `Jenkinsfile` pipeline for automated testing, building, and deployment.
