ALTER TABLE users
  MODIFY COLUMN user_role ENUM('OWNER', 'TENANT', 'CONTRACTOR') NOT NULL;

CREATE TABLE IF NOT EXISTS vendor_profiles (
  user_id CHAR(36) NOT NULL PRIMARY KEY,
  company_name VARCHAR(120) NOT NULL,
  specialty ENUM('PLUMBING', 'ELECTRICAL', 'HVAC', 'APPLIANCE', 'STRUCTURAL', 'GENERAL') NOT NULL DEFAULT 'GENERAL',
  service_area VARCHAR(120) NOT NULL DEFAULT '',
  hourly_rate_cents BIGINT UNSIGNED NOT NULL DEFAULT 0,
  created_at DATETIME(6) NOT NULL,
  updated_at DATETIME(6) NOT NULL,
  CONSTRAINT vendor_profiles_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE maintenance_requests
  ADD COLUMN assigned_vendor_id CHAR(36) NULL AFTER assigned_to,
  ADD COLUMN verified_at DATETIME(6) NULL AFTER resolved_at,
  ADD COLUMN verified_by_user_id CHAR(36) NULL AFTER verified_at,
  ADD KEY maintenance_vendor_idx (assigned_vendor_id);

CREATE TABLE IF NOT EXISTS maintenance_quotations (
  id CHAR(36) NOT NULL PRIMARY KEY,
  request_id CHAR(36) NOT NULL,
  vendor_user_id CHAR(36) NOT NULL,
  amount_cents BIGINT UNSIGNED NOT NULL,
  estimated_days INT UNSIGNED NOT NULL DEFAULT 1,
  scope_notes VARCHAR(600) NOT NULL,
  status ENUM('PENDING', 'APPROVED', 'REJECTED') NOT NULL DEFAULT 'PENDING',
  reviewed_by_user_id CHAR(36) NULL,
  review_note VARCHAR(400) NOT NULL DEFAULT '',
  reviewed_at DATETIME(6) NULL,
  created_at DATETIME(6) NOT NULL,
  KEY quotations_request_idx (request_id, status),
  KEY quotations_vendor_idx (vendor_user_id),
  CONSTRAINT quotations_request_fk FOREIGN KEY (request_id) REFERENCES maintenance_requests(id) ON DELETE CASCADE,
  CONSTRAINT quotations_vendor_fk FOREIGN KEY (vendor_user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS maintenance_photos (
  id CHAR(36) NOT NULL PRIMARY KEY,
  request_id CHAR(36) NOT NULL,
  uploaded_by_user_id CHAR(36) NOT NULL,
  stage ENUM('BEFORE', 'AFTER') NOT NULL,
  caption VARCHAR(200) NOT NULL DEFAULT '',
  image_data MEDIUMTEXT NOT NULL,
  created_at DATETIME(6) NOT NULL,
  KEY photos_request_idx (request_id, stage, created_at),
  CONSTRAINT photos_request_fk FOREIGN KEY (request_id) REFERENCES maintenance_requests(id) ON DELETE CASCADE,
  CONSTRAINT photos_uploader_fk FOREIGN KEY (uploaded_by_user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
