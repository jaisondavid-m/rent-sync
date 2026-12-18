package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"

	"server/internal/domain"
)

//go:embed migrations/*.sql
var migrations embed.FS

type MySQL struct {
	db *sql.DB
}

func OpenMySQL(ctx context.Context, dsn string, requireTLS bool) (*MySQL, error) {
	driverConfig, err := mysql.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse MySQL DSN: %w", err)
	}
	if requireTLS && (driverConfig.TLSConfig == "" || driverConfig.TLSConfig == "false" ||
		driverConfig.TLSConfig == "skip-verify" || driverConfig.TLSConfig == "preferred") {
		return nil, errors.New("MYSQL_DSN must enable certificate-validated TLS outside development")
	}
	driverConfig.ParseTime = true
	if driverConfig.Loc == nil {
		driverConfig.Loc = time.UTC
	}

	db, err := sql.Open("mysql", driverConfig.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("open MySQL connection: %w", err)
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to MySQL: %w", err)
	}

	store := &MySQL{db: db}
	if err := store.migrate(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("apply database migrations: %w", err)
	}
	return store, nil
}

func (m *MySQL) Close() error {
	return m.db.Close()
}

func (m *MySQL) DB() *sql.DB {
	return m.db
}

func (m *MySQL) PurgeExpired(ctx context.Context, now time.Time) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	retentionCutoff := now.UTC().Add(-30 * 24 * time.Hour)
	if _, err := tx.ExecContext(ctx, `DELETE FROM auth_tokens
		WHERE expires_at < ? OR used_at < ?`, retentionCutoff, retentionCutoff); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM auth_sessions
		WHERE expires_at < ? OR revoked_at < ?`, retentionCutoff, retentionCutoff); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM auth_rate_limits
		WHERE window_started_at < ?`, now.UTC().Add(-24*time.Hour)); err != nil {
		return err
	}
	return tx.Commit()
}

func (m *MySQL) migrate(ctx context.Context) error {
	if _, err := m.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version VARCHAR(100) NOT NULL PRIMARY KEY,
		applied_at DATETIME(6) NOT NULL
	) ENGINE=InnoDB`); err != nil {
		return err
	}

	files, err := migrations.ReadDir("migrations")
	if err != nil {
		return err
	}
	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}
		version := strings.TrimSuffix(file.Name(), path.Ext(file.Name()))
		var applied string
		err := m.db.QueryRowContext(ctx, `SELECT version FROM schema_migrations WHERE version = ?`, version).Scan(&applied)
		if err == nil {
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		migration, err := migrations.ReadFile("migrations/" + file.Name())
		if err != nil {
			return err
		}
		for _, statement := range strings.Split(string(migration), ";") {
			statement = strings.TrimSpace(statement)
			if statement == "" {
				continue
			}
			if _, err := m.db.ExecContext(ctx, statement); err != nil {
				return fmt.Errorf("migration %s: %w", version, err)
			}
		}
		if _, err := m.db.ExecContext(ctx, `INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`, version, time.Now().UTC()); err != nil {
			return err
		}
	}
	return nil
}

func (m *MySQL) CreateUser(ctx context.Context, user domain.User, tokenHash string, expiresAt time.Time, invitationCodeHash string) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var invitationID sql.NullString
	if invitationCodeHash != "" {
		if user.Role != domain.RoleTenant {
			return domain.ErrInvalidInvitation
		}
		now := time.Now().UTC()
		err := tx.QueryRowContext(ctx, `SELECT id FROM property_invitations
			WHERE code_hash = ? AND claimed_by_user_id IS NULL AND used_at IS NULL AND expires_at > ?
			AND (reserved_by_user_id IS NULL OR reservation_expires_at <= ?)
			FOR UPDATE`, invitationCodeHash, now, now).Scan(&invitationID)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrInvalidInvitation
		}
		if err != nil {
			return err
		}
	}

	_, err = tx.ExecContext(ctx, `INSERT INTO users
		(id, full_name, email, phone, password_hash, user_role, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		user.ID, user.FullName, user.Email, user.Phone, user.PasswordHash, user.Role, domain.StatusPending, user.CreatedAt.UTC())
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return domain.ErrEmailTaken
		}
		return err
	}
	if invitationID.Valid {
		result, err := tx.ExecContext(ctx, `UPDATE property_invitations
			SET reserved_by_user_id = ?, reservation_expires_at = ?
			WHERE id = ? AND claimed_by_user_id IS NULL AND used_at IS NULL AND expires_at > ?
			AND (reserved_by_user_id IS NULL OR reservation_expires_at <= ?)`,
			user.ID, expiresAt.UTC(), invitationID.String, time.Now().UTC(), time.Now().UTC())
		if err != nil {
			return err
		}
		changed, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if changed != 1 {
			return domain.ErrInvalidInvitation
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO auth_tokens
		(token_hash, user_id, token_type, invitation_id, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		tokenHash, user.ID, domain.TokenVerification, invitationID, expiresAt.UTC(), user.CreatedAt.UTC())
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (m *MySQL) FindUserByEmail(ctx context.Context, email string) (domain.User, error) {
	user, err := scanUser(m.db.QueryRowContext(ctx, `SELECT id, full_name, email, phone, password_hash, user_role,
		status, email_verified_at, last_login_at, created_at FROM users WHERE email = ?`, email))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return user, err
}

func (m *MySQL) IssueToken(ctx context.Context, email, tokenType, tokenHash string, expiresAt time.Time) (*domain.User, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	user, err := scanUser(tx.QueryRowContext(ctx, `SELECT id, full_name, email, phone, password_hash, user_role,
		status, email_verified_at, last_login_at, created_at FROM users WHERE email = ? FOR UPDATE`, email))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if (tokenType == domain.TokenVerification && user.Status != domain.StatusPending) ||
		(tokenType == domain.TokenPasswordReset && (user.Status != domain.StatusActive || user.EmailVerifiedAt == nil)) {
		return nil, nil
	}

	now := time.Now().UTC()
	var invitationID sql.NullString
	if tokenType == domain.TokenVerification {
		err := tx.QueryRowContext(ctx, `SELECT invitation_id FROM auth_tokens
			WHERE user_id = ? AND token_type = ? AND used_at IS NULL
			ORDER BY created_at DESC LIMIT 1 FOR UPDATE`, user.ID, tokenType).Scan(&invitationID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE auth_tokens SET used_at = ?
		WHERE user_id = ? AND token_type = ? AND used_at IS NULL`, now, user.ID, tokenType); err != nil {
		return nil, err
	}
	if invitationID.Valid {
		result, err := tx.ExecContext(ctx, `UPDATE property_invitations SET reservation_expires_at = ?
			WHERE id = ? AND reserved_by_user_id = ? AND claimed_by_user_id IS NULL AND used_at IS NULL`,
			expiresAt.UTC(), invitationID.String, user.ID)
		if err != nil {
			return nil, err
		}
		changed, err := result.RowsAffected()
		if err != nil {
			return nil, err
		}
		if changed != 1 {
			return nil, domain.ErrInvalidInvitation
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO auth_tokens
		(token_hash, user_id, token_type, invitation_id, expires_at, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		tokenHash, user.ID, tokenType, invitationID, expiresAt.UTC(), now); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &user, nil
}

func (m *MySQL) VerifyEmail(ctx context.Context, tokenHash string, now time.Time) (bool, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	var userID string
	var invitationID sql.NullString
	var expiresAt time.Time
	var usedAt sql.NullTime
	err = tx.QueryRowContext(ctx, `SELECT user_id, invitation_id, expires_at, used_at FROM auth_tokens
		WHERE token_hash = ? AND token_type = ? FOR UPDATE`, tokenHash, domain.TokenVerification).
		Scan(&userID, &invitationID, &expiresAt, &usedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if usedAt.Valid || !expiresAt.After(now) {
		return false, nil
	}

	result, err := tx.ExecContext(ctx, `UPDATE users SET status = ?, email_verified_at = ?
		WHERE id = ? AND status = ? AND email_verified_at IS NULL`,
		domain.StatusActive, now.UTC(), userID, domain.StatusPending)
	if err != nil {
		return false, err
	}
	changed, err := result.RowsAffected()
	if err != nil || changed != 1 {
		return false, err
	}

	if invitationID.Valid {
		var propertyID string
		err := tx.QueryRowContext(ctx, `SELECT property_id FROM property_invitations
			WHERE id = ? AND reserved_by_user_id = ? AND reservation_expires_at > ?
			AND claimed_by_user_id IS NULL AND used_at IS NULL
			FOR UPDATE`, invitationID.String, userID, now.UTC()).Scan(&propertyID)
		if errors.Is(err, sql.ErrNoRows) {
			return false, domain.ErrInvalidInvitation
		}
		if err != nil {
			return false, err
		}
		result, err := tx.ExecContext(ctx, `UPDATE property_invitations
			SET claimed_by_user_id = ?, used_at = ?, reserved_by_user_id = NULL, reservation_expires_at = NULL
			WHERE id = ? AND reserved_by_user_id = ? AND claimed_by_user_id IS NULL AND used_at IS NULL`,
			userID, now.UTC(), invitationID.String, userID)
		if err != nil {
			return false, err
		}
		changed, err := result.RowsAffected()
		if err != nil || changed != 1 {
			return false, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO property_tenants (property_id, tenant_user_id, joined_at) VALUES (?, ?, ?)`,
			propertyID, userID, now.UTC()); err != nil {
			return false, err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE auth_tokens SET used_at = ? WHERE token_hash = ?`, now.UTC(), tokenHash); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (m *MySQL) ResetPassword(ctx context.Context, tokenHash, passwordHash string, now time.Time) (bool, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	var userID string
	var expiresAt time.Time
	var usedAt sql.NullTime
	err = tx.QueryRowContext(ctx, `SELECT user_id, expires_at, used_at FROM auth_tokens
		WHERE token_hash = ? AND token_type = ? FOR UPDATE`, tokenHash, domain.TokenPasswordReset).
		Scan(&userID, &expiresAt, &usedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if usedAt.Valid || !expiresAt.After(now) {
		return false, nil
	}
	result, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = ? WHERE id = ? AND status = ? AND email_verified_at IS NOT NULL`,
		passwordHash, userID, domain.StatusActive)
	if err != nil {
		return false, err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if changed != 1 {
		return false, nil
	}
	if _, err := tx.ExecContext(ctx, `UPDATE auth_tokens SET used_at = ? WHERE token_hash = ?`, now.UTC(), tokenHash); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE auth_sessions SET revoked_at = ?
		WHERE user_id = ? AND revoked_at IS NULL`, now.UTC(), userID); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (m *MySQL) CreateSession(ctx context.Context, session domain.Session, now time.Time) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE users SET last_login_at = ?
		WHERE id = ? AND status = ? AND email_verified_at IS NOT NULL`, now.UTC(), session.UserID, domain.StatusActive)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed != 1 {
		return domain.ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO auth_sessions
		(token_hash, csrf_hash, user_id, expires_at, created_at) VALUES (?, ?, ?, ?, ?)`,
		session.TokenHash, session.CSRFHash, session.UserID, session.ExpiresAt.UTC(), now.UTC()); err != nil {
		return err
	}
	return tx.Commit()
}

func (m *MySQL) GetSession(ctx context.Context, tokenHash string, now time.Time) (domain.Session, domain.User, error) {
	var session domain.Session
	var user domain.User
	var revokedAt, verifiedAt, lastLoginAt sql.NullTime
	err := m.db.QueryRowContext(ctx, `SELECT s.token_hash, s.csrf_hash, s.user_id, s.expires_at, s.revoked_at,
		u.id, u.full_name, u.email, u.phone, u.user_role, u.status, u.email_verified_at, u.last_login_at, u.created_at
		FROM auth_sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.revoked_at IS NULL AND s.expires_at > ?
		AND u.status = ? AND u.email_verified_at IS NOT NULL`, tokenHash, now.UTC(), domain.StatusActive).
		Scan(&session.TokenHash, &session.CSRFHash, &session.UserID, &session.ExpiresAt, &revokedAt,
			&user.ID, &user.FullName, &user.Email, &user.Phone, &user.Role, &user.Status,
			&verifiedAt, &lastLoginAt, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Session{}, domain.User{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Session{}, domain.User{}, err
	}
	if revokedAt.Valid {
		session.RevokedAt = &revokedAt.Time
	}
	if verifiedAt.Valid {
		user.EmailVerifiedAt = &verifiedAt.Time
	}
	if lastLoginAt.Valid {
		user.LastLoginAt = &lastLoginAt.Time
	}
	return session, user, nil
}

func (m *MySQL) SessionCSRFHash(ctx context.Context, tokenHash string, now time.Time) (string, error) {
	var csrfHash string
	err := m.db.QueryRowContext(ctx, `SELECT csrf_hash FROM auth_sessions
		WHERE token_hash = ? AND revoked_at IS NULL AND expires_at > ?`, tokenHash, now.UTC()).Scan(&csrfHash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	return csrfHash, err
}

func (m *MySQL) RevokeSession(ctx context.Context, tokenHash string, now time.Time) error {
	_, err := m.db.ExecContext(ctx, `UPDATE auth_sessions SET revoked_at = ?
		WHERE token_hash = ? AND revoked_at IS NULL`, now.UTC(), tokenHash)
	return err
}

func (m *MySQL) ConsumeRateLimit(ctx context.Context, key string, limit int, window time.Duration, now time.Time) (bool, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	cutoff := now.Add(-window).UTC()
	_, err = tx.ExecContext(ctx, `INSERT INTO auth_rate_limits (bucket_key, window_started_at, attempt_count)
		VALUES (?, ?, 1)
		ON DUPLICATE KEY UPDATE
		attempt_count = IF(window_started_at <= ?, 1, attempt_count + 1),
		window_started_at = IF(window_started_at <= ?, ?, window_started_at)`,
		key, now.UTC(), cutoff, cutoff, now.UTC())
	if err != nil {
		return false, err
	}
	var attempts uint32
	if err := tx.QueryRowContext(ctx, `SELECT attempt_count FROM auth_rate_limits
		WHERE bucket_key = ? FOR UPDATE`, key).Scan(&attempts); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return int(attempts) <= limit, nil
}

func (m *MySQL) CreateProperty(ctx context.Context, ownerID, name, address string, now time.Time) (domain.Property, error) {
	id, err := newUUID()
	if err != nil {
		return domain.Property{}, err
	}
	property := domain.Property{ID: id, Name: name, Address: address, CreatedAt: now.UTC()}
	result, err := m.db.ExecContext(ctx, `INSERT INTO properties (id, owner_user_id, name, address, created_at)
		SELECT ?, ?, ?, ?, ? FROM users WHERE id = ? AND user_role = ? AND status = ?`,
		property.ID, ownerID, name, address, now.UTC(), ownerID, domain.RoleOwner, domain.StatusActive)
	if err != nil {
		return domain.Property{}, err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return domain.Property{}, err
	}
	if changed != 1 {
		return domain.Property{}, domain.ErrForbidden
	}
	return property, nil
}

func (m *MySQL) CreateInvitation(ctx context.Context, ownerID, propertyID, codeHash string, expiresAt, now time.Time) error {
	id, err := newUUID()
	if err != nil {
		return err
	}
	result, err := m.db.ExecContext(ctx, `INSERT INTO property_invitations (id, property_id, code_hash, expires_at, created_at)
		SELECT ?, p.id, ?, ?, ? FROM properties p JOIN users u ON u.id = p.owner_user_id
		WHERE p.id = ? AND p.owner_user_id = ? AND u.user_role = ? AND u.status = ?`,
		id, codeHash, expiresAt.UTC(), now.UTC(), propertyID, ownerID, domain.RoleOwner, domain.StatusActive)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed != 1 {
		return domain.ErrForbidden
	}
	return nil
}

func scanUser(row interface{ Scan(...any) error }) (domain.User, error) {
	var user domain.User
	var verifiedAt, lastLoginAt sql.NullTime
	err := row.Scan(&user.ID, &user.FullName, &user.Email, &user.Phone, &user.PasswordHash, &user.Role,
		&user.Status, &verifiedAt, &lastLoginAt, &user.CreatedAt)
	if err != nil {
		return domain.User{}, err
	}
	if verifiedAt.Valid {
		user.EmailVerifiedAt = &verifiedAt.Time
	}
	if lastLoginAt.Valid {
		user.LastLoginAt = &lastLoginAt.Time
	}
	return user, nil
}

func newUUID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x",
		value[0:4], value[4:6], value[6:8], value[8:10], value[10:16]), nil
}
