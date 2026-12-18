CREATE TABLE IF NOT EXISTS inspections (
  id CHAR(36) NOT NULL PRIMARY KEY,
  property_id CHAR(36) NOT NULL,
  unit_id CHAR(36) NULL,
  inspector_user_id CHAR(36) NOT NULL,
  overall_rating ENUM('GOOD', 'FAIR', 'NEEDS_REPAIR') NOT NULL,
  health_score INT UNSIGNED NOT NULL,
  notes VARCHAR(1000) NOT NULL DEFAULT '',
  inspected_at DATETIME(6) NOT NULL,
  created_at DATETIME(6) NOT NULL,
  KEY inspections_property_idx (property_id, inspected_at),
  KEY inspections_unit_idx (unit_id, inspected_at),
  CONSTRAINT inspections_property_fk FOREIGN KEY (property_id) REFERENCES properties(id) ON DELETE CASCADE,
  CONSTRAINT inspections_unit_fk FOREIGN KEY (unit_id) REFERENCES units(id) ON DELETE SET NULL,
  CONSTRAINT inspections_user_fk FOREIGN KEY (inspector_user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS inspection_items (
  id CHAR(36) NOT NULL PRIMARY KEY,
  inspection_id CHAR(36) NOT NULL,
  room_area VARCHAR(80) NOT NULL,
  rating ENUM('GOOD', 'FAIR', 'NEEDS_REPAIR') NOT NULL,
  notes VARCHAR(500) NOT NULL DEFAULT '',
  defect_detected BOOLEAN NOT NULL DEFAULT FALSE,
  KEY inspection_items_parent_idx (inspection_id),
  CONSTRAINT inspection_items_parent_fk FOREIGN KEY (inspection_id) REFERENCES inspections(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
