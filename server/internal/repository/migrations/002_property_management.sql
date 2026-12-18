ALTER TABLE properties
  ADD COLUMN property_type VARCHAR(40) NOT NULL DEFAULT 'APARTMENT' AFTER address,
  ADD COLUMN floors INT UNSIGNED NOT NULL DEFAULT 1 AFTER property_type,
  ADD COLUMN description VARCHAR(500) NOT NULL DEFAULT '' AFTER floors,
  ADD COLUMN updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) AFTER created_at;

CREATE TABLE IF NOT EXISTS units (
  id CHAR(36) NOT NULL PRIMARY KEY,
  property_id CHAR(36) NOT NULL,
  unit_number VARCHAR(32) NOT NULL,
  floor_number INT NOT NULL DEFAULT 1,
  bedrooms TINYINT UNSIGNED NOT NULL DEFAULT 1,
  bathrooms DECIMAL(3,1) NOT NULL DEFAULT 1.0,
  monthly_rent_cents BIGINT UNSIGNED NOT NULL DEFAULT 0,
  status ENUM('VACANT', 'OCCUPIED', 'MAINTENANCE') NOT NULL DEFAULT 'VACANT',
  created_at DATETIME(6) NOT NULL,
  updated_at DATETIME(6) NOT NULL,
  UNIQUE KEY units_property_number_unique (property_id, unit_number),
  KEY units_property_floor_idx (property_id, floor_number),
  CONSTRAINT units_property_fk FOREIGN KEY (property_id) REFERENCES properties(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
