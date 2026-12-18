# RentSync

**Smart Property Management Meets Spatial Property Intelligence**  
*Built for the Snapdragon – Global Hackathon in collaboration with Propcare NW.*

---

## Why RentSync?

Property managers and landlords still run multi-million-dollar portfolios on scattered spreadsheets, WhatsApp threads, and disconnected rent trackers. When a tenant reports a leak, nobody can *see* where it is, how it affects the building's health, or how it ties to rent and inspections.

**RentSync brings every property, tenant, rupee, inspection, and repair into one calm, visual workspace—anchored by an interactive 3D Digital Twin.**

---

## What Makes RentSync Stand Out

### 1. Spatial Property Intelligence (Interactive 3D Building Twin)
Instead of burying managers in endless tables, RentSync turns every building into a **living architectural 3D model**:
- **Cinematic Launch & Exploded Floor View:** Watch floors separate smoothly in 3D to reveal every apartment's layout, occupancy, and health at a glance.
- **Instant Unit Inspector:** Click any apartment to see who lives there, monthly rent (`₹`), payment status, inspection score, and open repairs.
- **Live Spatial Issue Pins:** Maintenance requests appear directly on the affected room—click a pin to open the real ticket, or pin a new issue right in 3D.

### 2. Living 2D City Atmosphere
From the moment you open RentSync, a subtle, responsive isometric cityscape moves gently with your cursor—giving the entire platform the polish of a modern real-estate experience while keeping every card and number crisp and readable.

### 3. Built for Both Sides of the Door
- **For Property Owners & Propcare NW:** Portfolio-wide occupancy, rent collection vs. outstanding balances, room-by-room property inspections with automated health scores, and full repair triage.
- **For Tenants:** A dedicated portal to view their home, track monthly rent statements, report maintenance issues by exact room, message their manager, and follow real-time status updates.

### 4. Zero-Friction Judge Experience
No sign-up wall. On the login screen, click **Explore as Owner** or **Explore as Tenant** to step straight into a realistic, pre-populated portfolio featuring **Willow Creek Residences** (3 floors, 12 units) and **Oakwood Family Homes**.

---

## One-Command Launch (Docker + Nginx)

```bash
docker compose up -d --build
```

Then open **`http://localhost`** in your browser and click **Explore as Owner** or **Explore as Tenant**.

*(Automated CI/CD deployment is ready out of the box via `Jenkinsfile`, `docker-compose.yml`, and `nginx/default.conf`.)*
