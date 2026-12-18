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
