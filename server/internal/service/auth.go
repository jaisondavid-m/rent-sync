package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"server/internal/domain"
)

var (
	ErrInvalidInput       = errors.New("invalid request")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailUnverified    = errors.New("verify your email before signing in")
	ErrAccountUnavailable = errors.New("account is unavailable")
	ErrInvalidToken       = errors.New("invalid or expired token")
	ErrRateLimited        = errors.New("too many attempts; try again later")
	ErrEmailDelivery      = errors.New("email delivery is temporarily unavailable")
	ErrUnauthenticated    = errors.New("authentication required")
)

const (
	sessionLifetime = 30 * 24 * time.Hour
	verifyLifetime  = 24 * time.Hour
	resetLifetime   = time.Hour
	bcryptCost      = 12
)

var phonePattern = regexp.MustCompile(`^\+?[0-9][0-9 ().-]{5,27}$`)

type Store interface {
	CreateUser(context.Context, domain.User, string, time.Time, string) error
	FindUserByEmail(context.Context, string) (domain.User, error)
	IssueToken(context.Context, string, string, string, time.Time) (*domain.User, error)
	VerifyEmail(context.Context, string, time.Time) (bool, error)
	ResetPassword(context.Context, string, string, time.Time) (bool, error)
	CreateSession(context.Context, domain.Session, time.Time) error
	GetSession(context.Context, string, time.Time) (domain.Session, domain.User, error)
	SessionCSRFHash(context.Context, string, time.Time) (string, error)
	RevokeSession(context.Context, string, time.Time) error
	ConsumeRateLimit(context.Context, string, int, time.Duration, time.Time) (bool, error)
	CreateProperty(context.Context, string, string, string, time.Time) (domain.Property, error)
	CreateInvitation(context.Context, string, string, string, time.Time, time.Time) error
}

type Mailer interface {
	SendVerification(context.Context, string, string, string) error
	SendPasswordReset(context.Context, string, string, string) error
}

type Auth struct {
	store     Store
	mailer    Mailer
	debugMode bool
	now       func() time.Time
}

type Registration struct {
	FullName        string
	Email           string
	Phone           string
	Password        string
	ConfirmPassword string
	Role            string
	InvitationCode  string
}

type LoginResult struct {
	User      domain.User
	Session   string
	CSRFToken string
	ExpiresAt time.Time
}

func NewAuth(store Store, mailer Mailer, debugMode bool) *Auth {
	return &Auth{store: store, mailer: mailer, debugMode: debugMode, now: time.Now}
}

func (a *Auth) Register(ctx context.Context, input Registration) error {
	fullName := strings.TrimSpace(input.FullName)
	if utf8.RuneCountInString(fullName) < 2 || utf8.RuneCountInString(fullName) > 120 || hasControl(fullName) {
		return ErrInvalidInput
	}
	email, err := normalizeEmail(input.Email)
	if err != nil {
		return ErrInvalidInput
	}
	phone := strings.TrimSpace(input.Phone)
	if len(phone) > 32 || !phonePattern.MatchString(phone) {
		return ErrInvalidInput
	}
	if input.Role != domain.RoleOwner && input.Role != domain.RoleTenant && input.Role != domain.RoleContractor {
		return ErrInvalidInput
	}
	if len(input.Password) < 12 || len(input.Password) > 72 || !utf8.ValidString(input.Password) ||
		input.Password != input.ConfirmPassword {
		return ErrInvalidInput
	}

	invitationCode := strings.TrimSpace(input.InvitationCode)
	var invitationCodeHash string
	if input.Role != domain.RoleTenant && invitationCode != "" {
		return ErrInvalidInput
	}
	if input.Role == domain.RoleTenant && invitationCode != "" {
		if len(invitationCode) < 8 || len(invitationCode) > 128 || strings.ContainsAny(invitationCode, " \t\r\n") {
			return ErrInvalidInput
		}
		invitationCodeHash = HashToken(invitationCode)
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcryptCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	id, err := randomUUID()
	if err != nil {
		return fmt.Errorf("generate user id: %w", err)
	}
	token, tokenHash, err := NewToken()
	if err != nil {
		return err
	}
	now := a.now().UTC()
	user := domain.User{
		ID:           id,
		FullName:     fullName,
		Email:        email,
		Phone:        phone,
		PasswordHash: string(passwordHash),
		Role:         input.Role,
		Status:       domain.StatusPending,
		CreatedAt:    now,
	}
	if err := a.store.CreateUser(ctx, user, tokenHash, now.Add(verifyLifetime), invitationCodeHash); err != nil {
		return err
	}
	if err := a.mailer.SendVerification(ctx, user.Email, user.FullName, token); err != nil {
		return fmt.Errorf("%w: %v", ErrEmailDelivery, err)
	}
	return nil
}

func (a *Auth) Login(ctx context.Context, email, password string) (LoginResult, error) {
	normalizedEmail, err := normalizeEmail(email)
	if err != nil || len(password) == 0 || len(password) > 72 {
		return LoginResult{}, ErrInvalidCredentials
	}
	user, err := a.store.FindUserByEmail(ctx, normalizedEmail)
	if errors.Is(err, domain.ErrNotFound) {
		_ = bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(password))
		return LoginResult{}, ErrInvalidCredentials
	}
	if err != nil {
		return LoginResult{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return LoginResult{}, ErrInvalidCredentials
	}
	if user.Status == domain.StatusSuspended {
		return LoginResult{}, ErrAccountUnavailable
	}
	if user.Status != domain.StatusActive || user.EmailVerifiedAt == nil {
		return LoginResult{}, ErrEmailUnverified
	}

	rawSession, sessionHash, err := NewToken()
	if err != nil {
		return LoginResult{}, err
	}
	csrfToken, csrfHash, err := NewToken()
	if err != nil {
		return LoginResult{}, err
	}
	now := a.now().UTC()
	expires := now.Add(sessionLifetime)
	session := domain.Session{
		TokenHash: sessionHash,
		CSRFHash:  csrfHash,
		UserID:    user.ID,
		ExpiresAt: expires,
	}
	if err := a.store.CreateSession(ctx, session, now); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return LoginResult{}, ErrAccountUnavailable
		}
		return LoginResult{}, err
	}
	return LoginResult{User: user, Session: rawSession, CSRFToken: csrfToken, ExpiresAt: expires}, nil
}

func (a *Auth) Authenticate(ctx context.Context, rawSession string) (domain.User, error) {
	if !validToken(rawSession) {
		return domain.User{}, ErrUnauthenticated
	}
	_, user, err := a.store.GetSession(ctx, HashToken(rawSession), a.now().UTC())
	if errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, ErrUnauthenticated
	}
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

func (a *Auth) Logout(ctx context.Context, rawSession string) error {
	if !validToken(rawSession) {
		return nil
	}
	return a.store.RevokeSession(ctx, HashToken(rawSession), a.now().UTC())
}

func (a *Auth) CSRFMatches(ctx context.Context, rawSession, token string) (bool, error) {
	if !validToken(rawSession) || !validToken(token) {
		return false, nil
	}
	expected, err := a.store.SessionCSRFHash(ctx, HashToken(rawSession), a.now().UTC())
	if errors.Is(err, domain.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	actual := HashToken(token)
	return subtle.ConstantTimeCompare([]byte(expected), []byte(actual)) == 1, nil
}

func (a *Auth) VerifyEmail(ctx context.Context, token string) error {
	if !validToken(token) {
		return ErrInvalidToken
	}
	verified, err := a.store.VerifyEmail(ctx, HashToken(token), a.now().UTC())
	if err != nil {
		return err
	}
	if !verified {
		return ErrInvalidToken
	}
	return nil
}

func (a *Auth) ResendVerification(ctx context.Context, email string) error {
	normalizedEmail, err := normalizeEmail(email)
	if err != nil {
		return ErrInvalidInput
	}
	token, tokenHash, err := NewToken()
	if err != nil {
		return err
	}
	now := a.now().UTC()
	user, err := a.store.IssueToken(ctx, normalizedEmail, domain.TokenVerification, tokenHash, now.Add(verifyLifetime))
	if err != nil || user == nil {
		return err
	}
	if err := a.mailer.SendVerification(ctx, user.Email, user.FullName, token); err != nil {
		return fmt.Errorf("%w: %v", ErrEmailDelivery, err)
	}
	return nil
}

func (a *Auth) ForgotPassword(ctx context.Context, email string) error {
	normalizedEmail, err := normalizeEmail(email)
	if err != nil {
		return ErrInvalidInput
	}
	token, tokenHash, err := NewToken()
	if err != nil {
		return err
	}
	now := a.now().UTC()
	user, err := a.store.IssueToken(ctx, normalizedEmail, domain.TokenPasswordReset, tokenHash, now.Add(resetLifetime))
	if err != nil || user == nil {
		return err
	}
	if err := a.mailer.SendPasswordReset(ctx, user.Email, user.FullName, token); err != nil {
		return fmt.Errorf("%w: %v", ErrEmailDelivery, err)
	}
	return nil
}

func (a *Auth) ResetPassword(ctx context.Context, token, password, confirmPassword string) error {
	if !validToken(token) {
		return ErrInvalidToken
	}
	if len(password) < 12 || len(password) > 72 || !utf8.ValidString(password) || password != confirmPassword {
		return ErrInvalidInput
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	changed, err := a.store.ResetPassword(ctx, HashToken(token), string(passwordHash), a.now().UTC())
	if err != nil {
		return err
	}
	if !changed {
		return ErrInvalidToken
	}
	return nil
}

func (a *Auth) Allow(ctx context.Context, action, ip, email string, limit int, window time.Duration) (bool, error) {
	if a.debugMode {
		return true, nil
	}

	keys := []string{HashToken(action + "\x00ip\x00" + ip)}
	if email != "" {
		normalized, err := normalizeEmail(email)
		if err == nil {
			keys = append(keys, HashToken(action+"\x00email\x00"+normalized))
		}
	}
	allowed := true
	for _, key := range keys {
		ok, err := a.store.ConsumeRateLimit(ctx, key, limit, window, a.now().UTC())
		if err != nil {
			return false, err
		}
		allowed = allowed && ok
	}
	return allowed, nil
}

func (a *Auth) CreateProperty(ctx context.Context, ownerID, name, address string) (domain.Property, error) {
	name = strings.TrimSpace(name)
	address = strings.TrimSpace(address)
	if utf8.RuneCountInString(name) < 2 || utf8.RuneCountInString(name) > 120 || hasControl(name) ||
		utf8.RuneCountInString(address) < 4 || utf8.RuneCountInString(address) > 255 || hasControl(address) {
		return domain.Property{}, ErrInvalidInput
	}
	return a.store.CreateProperty(ctx, ownerID, name, address, a.now().UTC())
}

func (a *Auth) CreateInvitation(ctx context.Context, ownerID, propertyID string) (string, error) {
	if !validUUID(propertyID) {
		return "", ErrInvalidInput
	}
	code, codeHash, err := NewToken()
	if err != nil {
		return "", err
	}
	now := a.now().UTC()
	if err := a.store.CreateInvitation(ctx, ownerID, propertyID, codeHash, now.Add(7*24*time.Hour), now); err != nil {
		return "", err
	}
	return code, nil
}

func normalizeEmail(value string) (string, error) {
	value = strings.TrimSpace(value)
	if len(value) > 254 || strings.ContainsAny(value, "\r\n\t ") {
		return "", ErrInvalidInput
	}
	parsed, err := mail.ParseAddress(value)
	if err != nil || parsed.Address != value || !strings.Contains(value, "@") {
		return "", ErrInvalidInput
	}
	return strings.ToLower(value), nil
}

func hasControl(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

func NewToken() (string, string, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", "", fmt.Errorf("generate secure token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw[:])
	return token, HashToken(token), nil
}

func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func validToken(token string) bool {
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	return err == nil && len(decoded) == 32
}

func randomUUID() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	hexValue := hex.EncodeToString(raw)
	return fmt.Sprintf("%s-%s-%s-%s-%s", hexValue[0:8], hexValue[8:12], hexValue[12:16], hexValue[16:20], hexValue[20:32]), nil
}

func validUUID(value string) bool {
	if len(value) != 36 {
		return false
	}
	decoded, err := hex.DecodeString(strings.ReplaceAll(value, "-", ""))
	return err == nil && len(decoded) == 16 &&
		value[8] == '-' && value[13] == '-' && value[18] == '-' && value[23] == '-'
}

var dummyPasswordHash = func() []byte {
	hash, err := bcrypt.GenerateFromPassword([]byte("not-a-real-user-password"), bcryptCost)
	if err != nil {
		panic("initialize password verifier: " + err.Error())
	}
	return hash
}()

func VerificationURL(appURL, token string) string {
	return appURL + "/verify-email?token=" + url.QueryEscape(token)
}

func PasswordResetURL(appURL, token string) string {
	return appURL + "/reset-password?token=" + url.QueryEscape(token)
}
