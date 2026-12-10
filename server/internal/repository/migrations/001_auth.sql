CREATE TABLE IF NOT EXISTS schema_migrations (
  version VARCHAR(100) NOT NULL PRIMARY KEY,
  applied_at DATETIME(6) NOT NULL
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS users (
  id CHAR(36) NOT NULL PRIMARY KEY,
  full_name VARCHAR(120) NOT NULL,
  email VARCHAR(254) NOT NULL,
  phone VARCHAR(32) NOT NULL,
  password_hash VARCHAR(60) NOT NULL,
  user_role ENUM('OWNER', 'TENANT') NOT NULL,
  status ENUM('PENDING', 'ACTIVE', 'SUSPENDED') NOT NULL DEFAULT 'PENDING',
  email_verified_at DATETIME(6) NULL,
  last_login_at DATETIME(6) NULL,
  created_at DATETIME(6) NOT NULL,
  UNIQUE KEY users_email_unique (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS properties (
  id CHAR(36) NOT NULL PRIMARY KEY,
  owner_user_id CHAR(36) NOT NULL,
  name VARCHAR(120) NOT NULL,
  address VARCHAR(255) NOT NULL,
  created_at DATETIME(6) NOT NULL,
  KEY properties_owner_idx (owner_user_id),
  CONSTRAINT properties_owner_fk FOREIGN KEY (owner_user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS property_invitations (
  id CHAR(36) NOT NULL PRIMARY KEY,
  property_id CHAR(36) NOT NULL,
  code_hash CHAR(64) NOT NULL,
  expires_at DATETIME(6) NOT NULL,
  reserved_by_user_id CHAR(36) NULL,
  reservation_expires_at DATETIME(6) NULL,
  claimed_by_user_id CHAR(36) NULL,
  used_at DATETIME(6) NULL,
  created_at DATETIME(6) NOT NULL,
  UNIQUE KEY property_invitations_code_unique (code_hash),
  KEY property_invitations_property_idx (property_id),
  KEY property_invitations_expiry_idx (expires_at, reservation_expires_at),
  CONSTRAINT property_invitations_property_fk FOREIGN KEY (property_id) REFERENCES properties(id),
  CONSTRAINT property_invitations_claimed_user_fk FOREIGN KEY (claimed_by_user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS property_tenants (
  property_id CHAR(36) NOT NULL,
  tenant_user_id CHAR(36) NOT NULL,
  joined_at DATETIME(6) NOT NULL,
  PRIMARY KEY (property_id, tenant_user_id),
  CONSTRAINT property_tenants_property_fk FOREIGN KEY (property_id) REFERENCES properties(id),
  CONSTRAINT property_tenants_user_fk FOREIGN KEY (tenant_user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS auth_tokens (
  token_hash CHAR(64) NOT NULL PRIMARY KEY,
  user_id CHAR(36) NOT NULL,
  token_type ENUM('VERIFICATION', 'PASSWORD_RESET') NOT NULL,
  invitation_id CHAR(36) NULL,
  expires_at DATETIME(6) NOT NULL,
  used_at DATETIME(6) NULL,
  created_at DATETIME(6) NOT NULL,
  KEY auth_tokens_user_type_idx (user_id, token_type),
  KEY auth_tokens_expiry_idx (expires_at),
  CONSTRAINT auth_tokens_user_fk FOREIGN KEY (user_id) REFERENCES users(id),
  CONSTRAINT auth_tokens_invitation_fk FOREIGN KEY (invitation_id) REFERENCES property_invitations(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS auth_sessions (
  token_hash CHAR(64) NOT NULL PRIMARY KEY,
  csrf_hash CHAR(64) NOT NULL,
  user_id CHAR(36) NOT NULL,
  expires_at DATETIME(6) NOT NULL,
  revoked_at DATETIME(6) NULL,
  created_at DATETIME(6) NOT NULL,
  KEY auth_sessions_user_idx (user_id),
  KEY auth_sessions_expiry_idx (expires_at, revoked_at),
  CONSTRAINT auth_sessions_user_fk FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS auth_rate_limits (
  bucket_key CHAR(64) NOT NULL PRIMARY KEY,
  window_started_at DATETIME(6) NOT NULL,
  attempt_count INT UNSIGNED NOT NULL,
  KEY auth_rate_limits_window_idx (window_started_at)
) ENGINE=InnoDB;
