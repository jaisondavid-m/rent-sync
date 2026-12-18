CREATE TABLE IF NOT EXISTS leases (
  id CHAR(36) NOT NULL PRIMARY KEY,
  property_id CHAR(36) NOT NULL,
  unit_id CHAR(36) NOT NULL,
  tenant_user_id CHAR(36) NOT NULL,
  monthly_rent_cents BIGINT UNSIGNED NOT NULL DEFAULT 0,
  lease_start DATE NOT NULL,
  lease_end DATE NULL,
  move_in_status ENUM('PENDING_MOVE_IN', 'ACTIVE', 'MOVED_OUT') NOT NULL DEFAULT 'ACTIVE',
  created_at DATETIME(6) NOT NULL,
  updated_at DATETIME(6) NOT NULL,
  KEY leases_property_idx (property_id),
  KEY leases_unit_idx (unit_id),
  KEY leases_tenant_idx (tenant_user_id),
  CONSTRAINT leases_property_fk FOREIGN KEY (property_id) REFERENCES properties(id) ON DELETE CASCADE,
  CONSTRAINT leases_unit_fk FOREIGN KEY (unit_id) REFERENCES units(id) ON DELETE CASCADE,
  CONSTRAINT leases_tenant_fk FOREIGN KEY (tenant_user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
