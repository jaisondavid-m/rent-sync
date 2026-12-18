CREATE TABLE IF NOT EXISTS maintenance_requests (
  id CHAR(36) NOT NULL PRIMARY KEY,
  property_id CHAR(36) NOT NULL,
  unit_id CHAR(36) NULL,
  reporter_user_id CHAR(36) NOT NULL,
  assigned_to VARCHAR(120) NOT NULL DEFAULT '',
  room_location VARCHAR(80) NOT NULL,
  category ENUM('PLUMBING', 'ELECTRICAL', 'HVAC', 'APPLIANCE', 'STRUCTURAL', 'GENERAL') NOT NULL DEFAULT 'GENERAL',
  priority ENUM('LOW', 'MEDIUM', 'HIGH', 'URGENT') NOT NULL DEFAULT 'MEDIUM',
  status ENUM('OPEN', 'IN_PROGRESS', 'RESOLVED', 'CANCELLED') NOT NULL DEFAULT 'OPEN',
  title VARCHAR(140) NOT NULL,
  description TEXT NOT NULL,
  created_at DATETIME(6) NOT NULL,
  updated_at DATETIME(6) NOT NULL,
  resolved_at DATETIME(6) NULL,
  KEY maintenance_property_status_idx (property_id, status),
  KEY maintenance_unit_idx (unit_id),
  KEY maintenance_reporter_idx (reporter_user_id),
  CONSTRAINT maintenance_property_fk FOREIGN KEY (property_id) REFERENCES properties(id) ON DELETE CASCADE,
  CONSTRAINT maintenance_unit_fk FOREIGN KEY (unit_id) REFERENCES units(id) ON DELETE SET NULL,
  CONSTRAINT maintenance_reporter_fk FOREIGN KEY (reporter_user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS maintenance_audit_logs (
  id CHAR(36) NOT NULL PRIMARY KEY,
  request_id CHAR(36) NOT NULL,
  actor_user_id CHAR(36) NOT NULL,
  from_status VARCHAR(24) NOT NULL,
  to_status VARCHAR(24) NOT NULL,
  note VARCHAR(500) NOT NULL DEFAULT '',
  is_internal BOOLEAN NOT NULL DEFAULT FALSE,
  created_at DATETIME(6) NOT NULL,
  KEY maintenance_audit_req_idx (request_id, created_at),
  CONSTRAINT maintenance_audit_req_fk FOREIGN KEY (request_id) REFERENCES maintenance_requests(id) ON DELETE CASCADE,
  CONSTRAINT maintenance_audit_actor_fk FOREIGN KEY (actor_user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
