# RentSync — Demo Credentials & Seed Guide

> **Note:** Demo accounts and seeded data are intended strictly for `APP_ENV=development` and demonstration environments (`DEMO_MODE=true`). Never use these credentials in production.

## Seed & Reset Commands

Run from `e:\Projects\rent-sync\server`:

- **Seed idempotently (preserves all existing real & demo records):**
  ```powershell
  go run ./cmd/seed
  ```
- **Reset only deterministic demo records and re-seed (preserves non-demo user data):**
  ```powershell
  go run ./cmd/seed --reset
  ```

---

## Demo Accounts by Role

### Property Owners (2)
| Name | Email | Password | Portfolio |
|---|---|---|---|
| Aravind Krishnan (Propcare NW) *(Quick Demo Owner)* | `owner@rentsync.demo` | `DemoOwner2026!` | Willow Creek Residences (12 units), Oakwood Family Homes (4 units) |
| Meera Kapoor (Cedar Estates) | `meera.kapoor@example.com` | `DemoOwner2026!` | Cedar Grove Apartments (4 units) |

### Contractors / Vendors (4)
| Name | Company | Specialty | Email | Password |
|---|---|---|---|---|
| Kiran Deshpande *(Quick Demo Contractor)* | Apex Plumbing & MEP | `PLUMBING` | `contractor@rentsync.demo` | `DemoContractor2026!` |
| Suresh Babu | VoltCraft Electricals | `ELECTRICAL` | `contractor2@rentsync.demo` | `DemoContractor2026!` |
| Deepak Sharma | BreezeLine HVAC Services | `HVAC` | `deepak.sharma@example.com` | `DemoContractor2026!` |
| Ravi Menon | Crestline Civil & Carpentry | `STRUCTURAL` | `ravi.menon@example.com` | `DemoContractor2026!` |

### Tenants (14)
All demo tenant accounts share password `DemoTenant2026!`.

| Name | Email | Property | Unit |
|---|---|---|---|
| Ananya Deshmukh *(Quick Demo Tenant)* | `tenant@rentsync.demo` | Willow Creek Residences | 201 |
| Rohan Kulkarni | `rohan.kulkarni@example.com` | Willow Creek Residences | 101 |
| Priya Nair | `priya.nair@example.com` | Willow Creek Residences | 102 |
| Vikramaditya Joshi | `vikram.joshi@example.com` | Willow Creek Residences | 103 |
| Meera Subramanian | `meera.s@example.com` | Willow Creek Residences | 202 |
| Arjun Malhotra | `arjun.m@example.com` | Willow Creek Residences | 203 |
| Kavya Reddy | `kavya.reddy@example.com` | Willow Creek Residences | 301 |
| Siddharth Verma | `siddharth.v@example.com` | Willow Creek Residences | 302 |
| Neha Chatterjee | `neha.c@example.com` | Willow Creek Residences | 303 |
| Kabir Mehta | `kabir.mehta@example.com` | Oakwood Family Homes | A1 |
| Divya Iyer | `divya.iyer@example.com` | Oakwood Family Homes | B1 |
| Aarav Sengupta | `aarav.sengupta@example.com` | Cedar Grove Apartments | G1 |
| Ishita Banerjee | `ishita.banerjee@example.com` | Cedar Grove Apartments | G2 |
| Nikhil Rao | `nikhil.rao@example.com` | Cedar Grove Apartments | F1 |
