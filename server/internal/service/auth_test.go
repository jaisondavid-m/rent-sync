package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"server/internal/domain"
)

type fakeToken struct {
	userID     string
	tokenType  string
	expiresAt  time.Time
	used       bool
	invitation string
}

type fakeStore struct {
	mu          sync.Mutex
	users       map[string]domain.User
	tokens      map[string]fakeToken
	sessions    map[string]domain.Session
	invitations map[string]string
	usedInvites map[string]bool
	memberships map[string]string
	rateCounts  map[string]int
	properties  map[string]string
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		users:       make(map[string]domain.User),
		tokens:      make(map[string]fakeToken),
		sessions:    make(map[string]domain.Session),
		invitations: make(map[string]string),
		usedInvites: make(map[string]bool),
		memberships: make(map[string]string),
		rateCounts:  make(map[string]int),
		properties:  make(map[string]string),
	}
}

func (s *fakeStore) CreateUser(_ context.Context, user domain.User, tokenHash string, expiresAt time.Time, invitationHash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.users[user.Email]; exists {
		return domain.ErrEmailTaken
	}
	if invitationHash != "" {
		if _, exists := s.invitations[invitationHash]; !exists || s.usedInvites[invitationHash] {
			return domain.ErrInvalidInvitation
		}
	}
	s.users[user.Email] = user
	s.tokens[tokenHash] = fakeToken{userID: user.ID, tokenType: domain.TokenVerification, expiresAt: expiresAt, invitation: invitationHash}
	return nil
}

func (s *fakeStore) FindUserByEmail(_ context.Context, email string) (domain.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	user, exists := s.users[email]
	if !exists {
		return domain.User{}, domain.ErrNotFound
	}
	return user, nil
}

func (s *fakeStore) IssueToken(_ context.Context, email, tokenType, tokenHash string, expiresAt time.Time) (*domain.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	user, exists := s.users[email]
	if !exists ||
		(tokenType == domain.TokenVerification && user.Status != domain.StatusPending) ||
		(tokenType == domain.TokenPasswordReset && user.Status != domain.StatusActive) {
		return nil, nil
	}
	s.tokens[tokenHash] = fakeToken{userID: user.ID, tokenType: tokenType, expiresAt: expiresAt}
	return &user, nil
}

func (s *fakeStore) VerifyEmail(_ context.Context, tokenHash string, now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	token, exists := s.tokens[tokenHash]
	if !exists || token.tokenType != domain.TokenVerification || token.used || !token.expiresAt.After(now) {
		return false, nil
	}
	user, exists := s.userByID(token.userID)
	if !exists || user.Status != domain.StatusPending {
		return false, nil
	}
	if token.invitation != "" {
		propertyID, exists := s.invitations[token.invitation]
		if !exists || s.usedInvites[token.invitation] {
			return false, domain.ErrInvalidInvitation
		}
		s.usedInvites[token.invitation] = true
		s.memberships[user.ID] = propertyID
	}
	user.Status = domain.StatusActive
	user.EmailVerifiedAt = &now
	s.users[user.Email] = user
	token.used = true
	s.tokens[tokenHash] = token
	return true, nil
}

func (s *fakeStore) ResetPassword(_ context.Context, tokenHash, passwordHash string, now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	token, exists := s.tokens[tokenHash]
	if !exists || token.tokenType != domain.TokenPasswordReset || token.used || !token.expiresAt.After(now) {
		return false, nil
	}
	user, exists := s.userByID(token.userID)
	if !exists || user.Status != domain.StatusActive {
		return false, nil
	}
	user.PasswordHash = passwordHash
	s.users[user.Email] = user
	token.used = true
	s.tokens[tokenHash] = token
	for key, session := range s.sessions {
		if session.UserID == user.ID {
			delete(s.sessions, key)
		}
	}
	return true, nil
}

func (s *fakeStore) CreateSession(_ context.Context, session domain.Session, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	user, exists := s.userByID(session.UserID)
	if !exists || user.Status != domain.StatusActive {
		return domain.ErrNotFound
	}
	user.LastLoginAt = &now
	s.users[user.Email] = user
	s.sessions[session.TokenHash] = session
	return nil
}

func (s *fakeStore) GetSession(_ context.Context, tokenHash string, now time.Time) (domain.Session, domain.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, exists := s.sessions[tokenHash]
	if !exists || session.RevokedAt != nil || !session.ExpiresAt.After(now) {
		return domain.Session{}, domain.User{}, domain.ErrNotFound
	}
	user, exists := s.userByID(session.UserID)
	if !exists || user.Status != domain.StatusActive || user.EmailVerifiedAt == nil {
		return domain.Session{}, domain.User{}, domain.ErrNotFound
	}
	return session, user, nil
}

func (s *fakeStore) SessionCSRFHash(_ context.Context, tokenHash string, now time.Time) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, exists := s.sessions[tokenHash]
	if !exists || session.RevokedAt != nil || !session.ExpiresAt.After(now) {
		return "", domain.ErrNotFound
	}
	return session.CSRFHash, nil
}

func (s *fakeStore) RevokeSession(_ context.Context, tokenHash string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if session, exists := s.sessions[tokenHash]; exists {
		session.RevokedAt = &now
		s.sessions[tokenHash] = session
	}
	return nil
}

func (s *fakeStore) ConsumeRateLimit(_ context.Context, key string, limit int, _ time.Duration, _ time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rateCounts[key]++
	return s.rateCounts[key] <= limit, nil
}

func (s *fakeStore) CreateProperty(_ context.Context, ownerID, name, address string, now time.Time) (domain.Property, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner, exists := s.userByID(ownerID)
	if !exists || owner.Role != domain.RoleOwner || owner.Status != domain.StatusActive {
		return domain.Property{}, domain.ErrForbidden
	}
	property := domain.Property{ID: "123e4567-e89b-42d3-a456-426614174000", Name: name, Address: address, CreatedAt: now}
	s.properties[property.ID] = ownerID
	return property, nil
}

func (s *fakeStore) CreateInvitation(_ context.Context, ownerID, propertyID, codeHash string, _, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.properties[propertyID] != ownerID {
		return domain.ErrForbidden
	}
	s.invitations[codeHash] = propertyID
	return nil
}

func (s *fakeStore) userByID(id string) (domain.User, bool) {
	for _, user := range s.users {
		if user.ID == id {
			return user, true
		}
	}
	return domain.User{}, false
}

type fakeMailer struct {
	verificationToken string
	resetToken        string
	err               error
}

func (m *fakeMailer) SendVerification(_ context.Context, _, _ string, token string) error {
	m.verificationToken = token
	return m.err
}

func (m *fakeMailer) SendPasswordReset(_ context.Context, _, _ string, token string) error {
	m.resetToken = token
	return m.err
}

func newTestAuth() (*Auth, *fakeStore, *fakeMailer) {
	store := newFakeStore()
	mailer := &fakeMailer{}
	auth := NewAuth(store, mailer, false)
	auth.now = func() time.Time { return time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC) }
	return auth, store, mailer
}

func registerAndVerify(t *testing.T, auth *Auth, mailer *fakeMailer, role string) domain.User {
	t.Helper()
	err := auth.Register(context.Background(), Registration{
		FullName: "  Alex Morgan ", Email: "Alex.Morgan@example.com", Phone: "+1 555-010-1234",
		Password: "A strong passphrase 2026!", ConfirmPassword: "A strong passphrase 2026!", Role: role,
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := auth.VerifyEmail(context.Background(), mailer.verificationToken); err != nil {
		t.Fatalf("verify email: %v", err)
	}
	user, err := auth.store.FindUserByEmail(context.Background(), "alex.morgan@example.com")
	if err != nil {
		t.Fatalf("find user: %v", err)
	}
	return user
}

func TestRegisterValidatesRoleAndStoresOnlyTokenHash(t *testing.T) {
	auth, store, mailer := newTestAuth()
	input := Registration{
		FullName: "Alex Morgan", Email: "alex@example.com", Phone: "+1 555-010-1234",
		Password: "A strong passphrase 2026!", ConfirmPassword: "A strong passphrase 2026!", Role: "ADMIN",
	}
	if err := auth.Register(context.Background(), input); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("Register(ADMIN) error = %v, want invalid input", err)
	}
	if len(store.users) != 0 {
		t.Fatal("ADMIN registration created a user")
	}

	input.Role = domain.RoleOwner
	input.Email = "Alex@Example.COM"
	if err := auth.Register(context.Background(), input); err != nil {
		t.Fatalf("Register(OWNER): %v", err)
	}
	user, exists := store.users["alex@example.com"]
	if !exists || user.Status != domain.StatusPending || user.Role != domain.RoleOwner {
		t.Fatalf("unexpected stored user: %+v", user)
	}
	if user.PasswordHash == input.Password || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)) != nil {
		t.Fatal("password was not stored as a valid bcrypt hash")
	}
	if mailer.verificationToken == "" || store.tokens[HashToken(mailer.verificationToken)].userID != user.ID {
		t.Fatal("verification email token was not stored by hash")
	}
	if _, exists := store.tokens[mailer.verificationToken]; exists {
		t.Fatal("raw verification token was stored")
	}
}

func TestRegisterRejectsInvalidRolesAndMismatchedPasswords(t *testing.T) {
	auth, _, _ := newTestAuth()
	base := Registration{
		FullName: "Alex Morgan", Email: "alex@example.com", Phone: "+1 555-010-1234",
		Password: "A strong passphrase 2026!", ConfirmPassword: "not the same", Role: domain.RoleTenant,
	}
	if err := auth.Register(context.Background(), base); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("mismatched confirmation error = %v, want invalid input", err)
	}
	base.ConfirmPassword = base.Password
	base.Role = "admin"
	if err := auth.Register(context.Background(), base); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("lowercase admin role error = %v, want invalid input", err)
	}
}

func TestTenantInvitationIsLinkedOnlyAfterEmailVerification(t *testing.T) {
	auth, store, mailer := newTestAuth()
	owner := registerAndVerify(t, auth, mailer, domain.RoleOwner)
	property, err := auth.CreateProperty(context.Background(), owner.ID, "Maple House", "12 Maple Street")
	if err != nil {
		t.Fatalf("create property: %v", err)
	}
	code, err := auth.CreateInvitation(context.Background(), owner.ID, property.ID)
	if err != nil {
		t.Fatalf("create invitation: %v", err)
	}

	err = auth.Register(context.Background(), Registration{
		FullName: "Taylor Tenant", Email: "tenant@example.com", Phone: "+1 555-010-3456",
		Password: "Another secure passphrase 2026", ConfirmPassword: "Another secure passphrase 2026",
		Role: domain.RoleTenant, InvitationCode: code,
	})
	if err != nil {
		t.Fatalf("register tenant: %v", err)
	}
	if len(store.memberships) != 0 {
		t.Fatal("tenant was linked before email verification")
	}
	if err := auth.VerifyEmail(context.Background(), mailer.verificationToken); err != nil {
		t.Fatalf("verify tenant email: %v", err)
	}
	tenant, err := store.FindUserByEmail(context.Background(), "tenant@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if store.memberships[tenant.ID] != property.ID {
		t.Fatal("verified tenant was not associated with the invited property")
	}
	if err := auth.VerifyEmail(context.Background(), mailer.verificationToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("reused verification token error = %v, want invalid token", err)
	}
}

func TestTenantCannotUseAnotherUsersPropertyInvitation(t *testing.T) {
	auth, _, mailer := newTestAuth()
	owner := registerAndVerify(t, auth, mailer, domain.RoleOwner)
	property, err := auth.CreateProperty(context.Background(), owner.ID, "Maple House", "12 Maple Street")
	if err != nil {
		t.Fatal(err)
	}

	if err := auth.Register(context.Background(), Registration{
		FullName: "Taylor Tenant", Email: "tenant@example.com", Phone: "+1 555-010-3456",
		Password: "Another secure passphrase 2026", ConfirmPassword: "Another secure passphrase 2026",
		Role: domain.RoleTenant,
	}); err != nil {
		t.Fatal(err)
	}
	if err := auth.VerifyEmail(context.Background(), mailer.verificationToken); err != nil {
		t.Fatal(err)
	}
	tenant, err := auth.store.FindUserByEmail(context.Background(), "tenant@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := auth.CreateInvitation(context.Background(), tenant.ID, property.ID); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("tenant invitation creation error = %v, want forbidden", err)
	}
}

func TestLoginLogoutAndPasswordResetRevokeSessions(t *testing.T) {
	auth, store, mailer := newTestAuth()
	user := registerAndVerify(t, auth, mailer, domain.RoleOwner)
	login, err := auth.Login(context.Background(), "ALEX.MORGAN@example.com", "A strong passphrase 2026!")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if _, exists := store.sessions[HashToken(login.Session)]; !exists {
		t.Fatal("session was not stored by hash")
	}
	if _, exists := store.sessions[login.Session]; exists {
		t.Fatal("raw session token was stored")
	}
	if _, err := auth.Authenticate(context.Background(), login.Session); err != nil {
		t.Fatalf("authenticate active session: %v", err)
	}

	if err := auth.ForgotPassword(context.Background(), user.Email); err != nil {
		t.Fatalf("forgot password: %v", err)
	}
	if err := auth.ResetPassword(context.Background(), mailer.resetToken, "New secure passphrase 2026!", "New secure passphrase 2026!"); err != nil {
		t.Fatalf("reset password: %v", err)
	}
	if _, err := auth.Authenticate(context.Background(), login.Session); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("session after reset error = %v, want unauthenticated", err)
	}
	if err := auth.ResetPassword(context.Background(), mailer.resetToken, "New secure passphrase 2026!", "New secure passphrase 2026!"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("reused reset token error = %v, want invalid token", err)
	}
	if _, err := auth.Login(context.Background(), user.Email, "A strong passphrase 2026!"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("old password login error = %v, want generic invalid credentials", err)
	}
	newLogin, err := auth.Login(context.Background(), user.Email, "New secure passphrase 2026!")
	if err != nil {
		t.Fatalf("login with reset password: %v", err)
	}
	matches, err := auth.CSRFMatches(context.Background(), newLogin.Session, newLogin.CSRFToken)
	if err != nil || !matches {
		t.Fatalf("session CSRF token matches=%v error=%v", matches, err)
	}
	matches, err = auth.CSRFMatches(context.Background(), newLogin.Session, login.CSRFToken)
	if err != nil || matches {
		t.Fatalf("wrong CSRF token matches=%v error=%v, want mismatch", matches, err)
	}
	if err := auth.Logout(context.Background(), newLogin.Session); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, err := auth.Authenticate(context.Background(), newLogin.Session); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("session after logout error = %v, want unauthenticated", err)
	}
}

func TestUnverifiedAndSuspendedAccountsCannotLogin(t *testing.T) {
	auth, store, _ := newTestAuth()
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("A strong passphrase 2026!"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}

	now := auth.now()
	store.users["pending@example.com"] = domain.User{
		ID: "pending-id", Email: "pending@example.com", PasswordHash: string(passwordHash),
		Role: domain.RoleOwner, Status: domain.StatusPending, CreatedAt: now,
	}
	if _, err := auth.Login(context.Background(), "pending@example.com", "A strong passphrase 2026!"); !errors.Is(err, ErrEmailUnverified) {
		t.Fatalf("unverified account error = %v, want email verification required", err)
	}
	verified := now
	store.users["suspended@example.com"] = domain.User{
		ID: "suspended-id", Email: "suspended@example.com", PasswordHash: string(passwordHash),
		Role: domain.RoleOwner, Status: domain.StatusSuspended, EmailVerifiedAt: &verified, CreatedAt: now,
	}
	if _, err := auth.Login(context.Background(), "suspended@example.com", "A strong passphrase 2026!"); !errors.Is(err, ErrAccountUnavailable) {
		t.Fatalf("suspended account error = %v, want unavailable", err)
	}
}

func TestRateLimitCountsByActionAndIdentifier(t *testing.T) {
	auth, _, _ := newTestAuth()
	for attempt := 1; attempt <= 2; attempt++ {
		allowed, err := auth.Allow(context.Background(), "login", "203.0.113.8", "person@example.com", 2, time.Minute)
		if err != nil || !allowed {
			t.Fatalf("attempt %d allowed=%v error=%v, want allowed", attempt, allowed, err)
		}

	}
	allowed, err := auth.Allow(context.Background(), "login", "203.0.113.8", "person@example.com", 2, time.Minute)
	if err != nil || allowed {
		t.Fatalf("attempt beyond limit allowed=%v error=%v, want blocked", allowed, err)
	}
}

func TestDebugModeDisablesRateLimits(t *testing.T) {
	store := newFakeStore()
	auth := NewAuth(store, &fakeMailer{}, true)

	for attempt := 0; attempt < 20; attempt++ {
		allowed, err := auth.Allow(context.Background(), "login", "203.0.113.8", "person@example.com", 1, time.Minute)
		if err != nil || !allowed {
			t.Fatalf("attempt %d allowed=%v error=%v, want allowed", attempt+1, allowed, err)
		}
	}
	if len(store.rateCounts) != 0 {
		t.Fatalf("debug mode recorded %d rate-limit attempts, want none", len(store.rateCounts))
	}
}

func TestExpiredVerificationAndResetTokensAreRejected(t *testing.T) {
	auth, store, mailer := newTestAuth()
	if err := auth.Register(context.Background(), Registration{
		FullName: "Alex Morgan", Email: "alex@example.com", Phone: "+1 555-010-1234",
		Password: "A strong passphrase 2026!", ConfirmPassword: "A strong passphrase 2026!", Role: domain.RoleOwner,
	}); err != nil {
		t.Fatal(err)
	}
	verificationHash := HashToken(mailer.verificationToken)
	token := store.tokens[verificationHash]
	token.expiresAt = auth.now().Add(-time.Second)
	store.tokens[verificationHash] = token
	if err := auth.VerifyEmail(context.Background(), mailer.verificationToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expired verification error = %v, want invalid token", err)
	}

	user := store.users["alex@example.com"]
	user.Status = domain.StatusActive
	verifiedAt := auth.now()
	user.EmailVerifiedAt = &verifiedAt
	store.users[user.Email] = user
	if err := auth.ForgotPassword(context.Background(), user.Email); err != nil {
		t.Fatal(err)
	}
	resetHash := HashToken(mailer.resetToken)
	resetToken := store.tokens[resetHash]
	resetToken.expiresAt = auth.now().Add(-time.Second)
	store.tokens[resetHash] = resetToken
	if err := auth.ResetPassword(context.Background(), mailer.resetToken, "New secure passphrase 2026!", "New secure passphrase 2026!"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expired reset error = %v, want invalid token", err)
	}
}
