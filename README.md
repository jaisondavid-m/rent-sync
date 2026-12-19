# RentSync

**Smart Property Management Meets Spatial & Edge-AI Property Intelligence**  
*Built for the Snapdragon – Global Hackathon in collaboration with Propcare NW.*

![RentSync Owner Overview](docs/screenshots/owner-overview.jpg)

---

## Why RentSync?

Property owners, managers, and contractors still run multi-crore portfolios on scattered spreadsheets, WhatsApp threads, and disconnected rent trackers. When a tenant spots a leak or crack, nobody can *see* where it is, verify what caused it, compare repair quotes cleanly, or connect it to the building's overall health.

**RentSync brings every property, tenant, contractor, rupee, inspection, and AI-assisted repair into one calm, visual workspace—anchored by an interactive 3D Digital Twin, on-device computer vision, and a living 2D city atmosphere.**

---

## What Makes RentSync Stand Out

### 1. Spatial Property Intelligence (Interactive 3D Building Twin)
Instead of burying managers in endless tables, RentSync turns every building into a **living architectural 3D model**:
- **Cinematic Launch & Exploded Floor View:** Watch floors separate smoothly in 3D to reveal every apartment's layout, occupancy, and health at a glance.
- **Instant Unit Inspector:** Click any apartment to see who lives there, monthly rent (`₹`), payment status, inspection score, and open repairs.
- **Live Spatial Issue Pins & AI Halos:** Maintenance requests appear directly on the affected room—with a distinct cyan halo on AI-inspected issues showing the original defect photo, confidence score, and recommended action.

| Interactive 3D Building Twin | Signature Exploded Floor View |
| :---: | :---: |
| ![3D Building Twin](docs/screenshots/3d-twin-exterior.jpg) | ![Exploded 3D View](docs/screenshots/3d-twin-exploded.jpg) |

---

### 2. AI Property Inspector (On-Device Vision to 3D Maintenance)
Tenants and owners can photograph any property defect—water leakage, wall cracks, mold/dampness, electrical faults, or plumbing damage—and turn it into an actionable, spatially pinned repair ticket:
- **Genuine On-Device Inference:** Runs client-side computer vision via **ONNX Runtime Web** (`WebGPU` with `WASM` CPU fallback) using an INT8 quantized model—honestly reporting the active runtime and real measured latency with zero fabricated predictions.
- **Snapdragon NPU Ready:** Includes a reproducible **Qualcomm AI Hub** (`ai-inference/qualcomm_ai_hub_export.py`) pipeline to compile and INT8-quantize defect detection models for Snapdragon NPU execution.
- **Historical Context & Safe Confirmation:** Combines visual detection with the unit's real past maintenance and inspection history, flags low-confidence (`< 65%`) results for manual review, and lets the user confirm or edit room, category, and severity before creating a ticket and pinning it to the 3D Twin.

---

### 3. Contractor & Vendor Intelligence
End-to-end repair accountability from issue to verified completion:
- **Report → Quotation → Approval → Repair → Verified Completion:** Contractors log into their own dedicated **Contractor Hub**, inspect open tickets, and submit itemized repair quotes.
- **Side-by-Side Quote Comparison:** Owners compare competing contractor quotations, approve or reject expenses with notes, and assign the winning vendor.
- **Before/After Proof & Verification:** Contractors upload before and after repair photos, and owners formally verify completion with full audit logging.

---

### 4. Complete Property, Maintenance, Rent & Inspection Workflows
Every number in RentSync is live, reconciled, and role-protected:
- **Portfolio & Units:** Multi-floor buildings (**Willow Creek Residences**, **Oakwood Family Homes**, **Cedar Grove Apartments**) with live occupancy tracking and unit-level management.
- **Maintenance Triage:** Room-tagged repair requests (`OPEN → IN_PROGRESS → RESOLVED`) with full audit trails and owner-tenant-contractor messaging.
- **Rent & Payments:** Clear multi-month financial ledger (`PAID`, `DUE`, `OVERDUE`, `PARTIALLY_PAID`) with receipt references.
- **Property Inspections:** Room-by-room condition checklists with automated health scoring (`GOOD`, `FAIR`, `NEEDS_REPAIR`) synced directly to the 3D twin.

| Properties Portfolio | Maintenance Triage |
| :---: | :---: |
| ![Properties Portfolio](docs/screenshots/properties-portfolio.jpg) | ![Maintenance Triage](docs/screenshots/maintenance-workflow.jpg) |

| Rent & Payments Ledger | Property Inspections |
| :---: | :---: |
| ![Rent and Payments](docs/screenshots/rent-payments.jpg) | ![Property Inspections](docs/screenshots/inspections.jpg) |

---

### 5. Dedicated Tenant & Contractor Portals
Tenants get a private portal to view their home, check rent statements, run AI defect inspections, and track repairs. Contractors get a focused workspace to submit quotes, upload repair photos, and manage assigned work orders.

![RentSync Tenant Portal](docs/screenshots/tenant-portal.jpg)

---

### 6. Zero-Friction Judge Experience
No sign-up wall. On the login screen, click **Explore as Owner**, **Explore as Tenant**, or **Explore as Contractor** to step straight into a realistic, pre-populated portfolio featuring **3 properties, 7 floors, 20 units, 14 tenants, 4 contractors, 16 maintenance workflows, competing quotes, and multi-month rent records**.

All demo credentials and idempotent database seed/reset commands are documented in [DEMO_CREDENTIALS.md](DEMO_CREDENTIALS.md).

---

## One-Command Launch (Docker + Nginx)

```bash
docker compose up -d --build
```

Then open **`http://localhost`** in your browser and click **Explore as Owner**, **Explore as Tenant**, or **Explore as Contractor**.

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

### AI Property Inspector & Edge Vision
- **Defect Detection & Bounding Boxes:** Client-side `onnxruntime-web` inference (`WebGPU` / `WASM`) with bounding-box overlays, severity estimates, and confidence percentages.
- **Deterministic Property Context:** Automatically surfaces prior tickets and room condition scores from the database without inventing facts.
- **Owner Review & 3D Sync:** Owners can approve or reject AI findings from the Dashboard or AI Inspector tab, and confirmed tickets appear immediately in the 3D Digital Twin.

### Contractor, Maintenance & Communication
- **Room-Level Issue Reporting:** Submit requests pinpointed to exact units and rooms (`Kitchen`, `Bathroom`, `Bedroom`, `Living Room`, `HVAC / Utility`, `Exterior / Common`) with categories and priorities (`LOW`, `MEDIUM`, `HIGH`, `URGENT`).
- **Quotations & Expense Approval:** Contractors submit quotes (`amount`, `estimated days`, `scope`); owners compare quotes, approve/reject, and verify completed repairs with before/after photos.
- **Real-Time In-App Notifications:** Automatic alerts for new maintenance issues, contractor assignments, quote decisions, payment receipts, and ticket comments, with unread counts and one-click mark-all-read.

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
