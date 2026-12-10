package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
	"time"

	"server/internal/domain"
)

func TestMySQLAuthenticationPersistence(t *testing.T) {
	dsn := os.Getenv("MYSQL_TEST_DSN")
	if dsn == "" {
		t.Skip("set MYSQL_TEST_DSN to an isolated MySQL test database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	store, err := OpenMySQL(ctx, dsn, false)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	ownerID, err := newUUID()
	if err != nil {
		t.Fatal(err)
	}
	tenantID, err := newUUID()
	if err != nil {
		t.Fatal(err)
	}
	ownerEmail := ownerID + "@example.test"
	tenantEmail := tenantID + "@example.test"
	ownerToken := tokenHash("owner-verification-" + ownerID)
	tenantToken := tokenHash("tenant-verification-" + tenantID)
	invitationCode := "invitation-" + ownerID
	invitationHash := tokenHash(invitationCode)
	rateLimitKey := tokenHash("test-rate-limit-" + ownerID)
	var propertyID string

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		exec := func(statement string, args ...any) {
			if _, err := store.db.ExecContext(cleanupCtx, statement, args...); err != nil {
				t.Errorf("integration test cleanup failed: %v", err)
			}
		}
		if propertyID != "" {
			exec(`DELETE FROM property_tenants WHERE property_id = ?`, propertyID)
			exec(`DELETE FROM auth_tokens WHERE invitation_id IN
				(SELECT id FROM property_invitations WHERE property_id = ?)`, propertyID)
			exec(`DELETE FROM property_invitations WHERE property_id = ?`, propertyID)
			exec(`DELETE FROM properties WHERE id = ?`, propertyID)
		}
		exec(`DELETE FROM auth_tokens WHERE user_id IN (?, ?)`, ownerID, tenantID)
		exec(`DELETE FROM auth_sessions WHERE user_id IN (?, ?)`, ownerID, tenantID)
		exec(`DELETE FROM auth_rate_limits WHERE bucket_key = ?`, rateLimitKey)
		exec(`DELETE FROM users WHERE id IN (?, ?)`, ownerID, tenantID)
	})

	now := time.Now().UTC()
	owner := domain.User{
		ID: ownerID, FullName: "Integration Owner", Email: ownerEmail, Phone: "+1 555-010-1000",
		PasswordHash: "bcrypt-hash-placeholder", Role: domain.RoleOwner, Status: domain.StatusPending, CreatedAt: now,
	}
	if err := store.CreateUser(ctx, owner, ownerToken, now.Add(24*time.Hour), ""); err != nil {
		t.Fatalf("create owner: %v", err)
	}
	verified, err := store.VerifyEmail(ctx, ownerToken, time.Now().UTC())
	if err != nil || !verified {
		t.Fatalf("verify owner: verified=%v error=%v", verified, err)
	}
	persistedOwner, err := store.FindUserByEmail(ctx, ownerEmail)
	if err != nil || persistedOwner.Status != domain.StatusActive || persistedOwner.EmailVerifiedAt == nil {
		t.Fatalf("owner persistence: user=%+v error=%v", persistedOwner, err)
	}

	property, err := store.CreateProperty(ctx, ownerID, "Integration Home", "1 Test Street", time.Now().UTC())
	if err != nil {
		t.Fatalf("create property: %v", err)
	}
	propertyID = property.ID
	if err := store.CreateInvitation(ctx, ownerID, propertyID, invitationHash, time.Now().Add(24*time.Hour), time.Now()); err != nil {
		t.Fatalf("create invitation: %v", err)
	}

	tenant := domain.User{
		ID: tenantID, FullName: "Integration Tenant", Email: tenantEmail, Phone: "+1 555-010-2000",
		PasswordHash: "bcrypt-hash-placeholder", Role: domain.RoleTenant, Status: domain.StatusPending, CreatedAt: time.Now().UTC(),
	}
	if err := store.CreateUser(ctx, tenant, tenantToken, time.Now().Add(24*time.Hour), invitationHash); err != nil {
		t.Fatalf("create tenant with invitation: %v", err)
	}
	verified, err = store.VerifyEmail(ctx, tenantToken, time.Now().UTC())
	if err != nil || !verified {
		t.Fatalf("verify tenant: verified=%v error=%v", verified, err)
	}
	var linkedTenantID string
	if err := store.db.QueryRowContext(ctx, `SELECT tenant_user_id FROM property_tenants
		WHERE property_id = ?`, propertyID).Scan(&linkedTenantID); err != nil || linkedTenantID != tenantID {
		t.Fatalf("tenant property association: linked=%q error=%v", linkedTenantID, err)
	}

	session := domain.Session{
		TokenHash: tokenHash("session-" + ownerID),
		CSRFHash:  tokenHash("csrf-" + ownerID),
		UserID:    ownerID,
		ExpiresAt: time.Now().Add(time.Hour),
	}
	if err := store.CreateSession(ctx, session, time.Now().UTC()); err != nil {
		t.Fatalf("create session: %v", err)
	}
	if _, user, err := store.GetSession(ctx, session.TokenHash, time.Now().UTC()); err != nil || user.ID != ownerID {
		t.Fatalf("read session: user=%+v error=%v", user, err)
	}
	if err := store.RevokeSession(ctx, session.TokenHash, time.Now().UTC()); err != nil {
		t.Fatalf("revoke session: %v", err)
	}
	if _, _, err := store.GetSession(ctx, session.TokenHash, time.Now().UTC()); err != domain.ErrNotFound {
		t.Fatalf("revoked session error = %v, want not found", err)
	}

	resetHash := tokenHash("reset-" + ownerID)
	if _, err := store.IssueToken(ctx, ownerEmail, domain.TokenPasswordReset, resetHash, time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("issue reset token: %v", err)
	}
	changed, err := store.ResetPassword(ctx, resetHash, "new-bcrypt-hash", time.Now().UTC())
	if err != nil || !changed {
		t.Fatalf("reset password: changed=%v error=%v", changed, err)
	}
	persistedOwner, err = store.FindUserByEmail(ctx, ownerEmail)
	if err != nil || persistedOwner.PasswordHash != "new-bcrypt-hash" {
		t.Fatalf("persisted reset password hash = %q, error=%v", persistedOwner.PasswordHash, err)
	}

	allowed, err := store.ConsumeRateLimit(ctx, rateLimitKey, 1, time.Minute, time.Now().UTC())
	if err != nil || !allowed {
		t.Fatalf("first rate-limit attempt allowed=%v error=%v", allowed, err)
	}
	allowed, err = store.ConsumeRateLimit(ctx, rateLimitKey, 1, time.Minute, time.Now().UTC())
	if err != nil || allowed {
		t.Fatalf("second rate-limit attempt allowed=%v error=%v", allowed, err)
	}
}

func tokenHash(value string) string {
	hash := sha256.Sum256([]byte(value))
	return hex.EncodeToString(hash[:])
}
