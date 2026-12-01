package auth

import (
	"context"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/mailer"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestAuthServiceRegisterLoginMe(t *testing.T) {
	pool := setupFeaturesTestDB(t)
	defer pool.Close()

	authRepo := NewPGRepository(pool)
	svc := NewService(authRepo, []byte("services-test-secret"))
	email := uniqueEmail("authsvc")
	password := "Password123"
	defer cleanupUsers(t, pool, []string{email})

	tokens, user, err := svc.Register(context.Background(), "  "+strings.ToUpper(email)+"  ", password, "auth-test-agent", "127.0.0.1")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if tokens.AccessToken == "" || tokens.RefreshToken == "" {
		t.Fatalf("expected non-empty access and refresh tokens")
	}
	if user.Email != email {
		t.Fatalf("expected normalized email %q, got %q", email, user.Email)
	}
	if user.OrganizationID == "" {
		t.Fatalf("expected organization id on registered user")
	}

	_, _, err = svc.Register(context.Background(), email, password, "", "")
	if !errors.Is(err, ErrEmailExists) {
		t.Fatalf("expected ErrEmailExists, got %v", err)
	}

	_, _, err = svc.Login(context.Background(), email, "wrong-password", "", "")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	loginTokens, loggedIn, err := svc.Login(context.Background(), email, password, "auth-test-agent", "127.0.0.1")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if loginTokens.AccessToken == "" || loginTokens.RefreshToken == "" {
		t.Fatalf("expected non-empty login tokens")
	}
	if loggedIn.ID != user.ID {
		t.Fatalf("expected login user id %s, got %s", user.ID, loggedIn.ID)
	}
	if loggedIn.OrganizationID != user.OrganizationID {
		t.Fatalf("expected login user organization id %s, got %s", user.OrganizationID, loggedIn.OrganizationID)
	}

	refreshedTokens, refreshedUser, err := svc.Refresh(context.Background(), loginTokens.RefreshToken, "auth-test-agent", "127.0.0.1")
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if refreshedTokens.AccessToken == "" || refreshedTokens.RefreshToken == "" {
		t.Fatalf("expected non-empty refreshed tokens")
	}
	if refreshedTokens.RefreshToken == loginTokens.RefreshToken {
		t.Fatalf("expected rotated refresh token")
	}
	if refreshedUser.OrganizationID != user.OrganizationID {
		t.Fatalf("expected refreshed user organization id %s, got %s", user.OrganizationID, refreshedUser.OrganizationID)
	}

	if err := svc.Logout(context.Background(), refreshedTokens.RefreshToken); err != nil {
		t.Fatalf("logout: %v", err)
	}

	_, _, err = svc.Refresh(context.Background(), refreshedTokens.RefreshToken, "auth-test-agent", "127.0.0.1")
	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("expected ErrInvalidRefreshToken after logout, got %v", err)
	}

	meUser, err := svc.Me(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("me existing user: %v", err)
	}
	if meUser.Email != email {
		t.Fatalf("expected me email %q, got %q", email, meUser.Email)
	}
	if meUser.OrganizationID != user.OrganizationID {
		t.Fatalf("expected me organization id %s, got %s", user.OrganizationID, meUser.OrganizationID)
	}

	_, err = svc.Me(context.Background(), "00000000-0000-0000-0000-000000000000")
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

type captureMailer struct {
	last mailer.Message
}

func (m *captureMailer) Send(_ context.Context, msg mailer.Message) error {
	m.last = msg
	return nil
}

func TestPasswordResetFlowRevokesSessions(t *testing.T) {
	pool := setupFeaturesTestDB(t)
	defer pool.Close()

	mail := &captureMailer{}
	repo := NewPGRepository(pool)
	svc := NewService(repo, []byte("services-test-secret")).WithMailer(mail)
	email := uniqueEmail("reset")
	defer cleanupUsers(t, pool, []string{email})
	ctx := context.Background()

	tokens, user, err := svc.Register(ctx, email, "Password123", "", "")
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	if err := svc.RequestPasswordReset(ctx, "unknown_"+email); err != nil {
		t.Fatalf("unknown e-mail must not error (no enumeration): %v", err)
	}
	if mail.last.To != "" {
		t.Fatal("no e-mail must be sent for unknown accounts")
	}

	if err := svc.RequestPasswordReset(ctx, strings.ToUpper(email)); err != nil {
		t.Fatalf("request reset: %v", err)
	}
	match := regexp.MustCompile(`[A-Z2-9]{10}`).FindString(mail.last.Body)
	if match == "" {
		t.Fatalf("expected a code in the e-mail body: %q", mail.last.Body)
	}

	if err := svc.ResetPassword(ctx, email, "AAAAAAAAAA", "NewPassword456"); !errors.Is(err, ErrInvalidResetCode) {
		t.Fatalf("wrong code must fail, got %v", err)
	}
	if err := svc.ResetPassword(ctx, email, match, "weak"); !errors.Is(err, ErrWeakPassword) {
		t.Fatalf("weak password must fail, got %v", err)
	}
	if err := svc.ResetPassword(ctx, email, match, "NewPassword456"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if err := svc.ResetPassword(ctx, email, match, "NewPassword789"); !errors.Is(err, ErrInvalidResetCode) {
		t.Fatalf("code must be single-use, got %v", err)
	}

	if _, _, err := svc.Refresh(ctx, tokens.RefreshToken, "", ""); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("existing sessions must be revoked after reset, got %v", err)
	}
	if _, _, err := svc.Login(ctx, email, "Password123", "", ""); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("old password must not work, got %v", err)
	}
	if _, logged, err := svc.Login(ctx, email, "NewPassword456", "", ""); err != nil || logged.ID != user.ID {
		t.Fatalf("new password must work: %v", err)
	}
}

func TestDeleteAccountRequiresPasswordAndRemovesUser(t *testing.T) {
	pool := setupFeaturesTestDB(t)
	defer pool.Close()

	svc := NewService(NewPGRepository(pool), []byte("services-test-secret"))
	email := uniqueEmail("delete")
	defer cleanupUsers(t, pool, []string{email})
	ctx := context.Background()

	_, user, err := svc.Register(ctx, email, "Password123", "", "")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := svc.DeleteAccount(ctx, user.ID, "wrong-password1"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
	if err := svc.DeleteAccount(ctx, user.ID, "Password123"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := svc.Me(ctx, user.ID); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("user must be gone, got %v", err)
	}
	var sessions int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM sessions WHERE user_id = $1`, user.ID).Scan(&sessions); err != nil {
		t.Fatal(err)
	}
	if sessions != 0 {
		t.Fatalf("sessions must be cascaded, found %d", sessions)
	}
}

func TestValidatePassword(t *testing.T) {
	for _, weak := range []string{"short1", "onlyletters", "1234567890", strings.Repeat("a1", 65)} {
		if err := ValidatePassword(weak); err == nil {
			t.Errorf("%q should be rejected", weak)
		}
	}
	if err := ValidatePassword("Password123"); err != nil {
		t.Errorf("valid password rejected: %v", err)
	}
}

func setupFeaturesTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		databaseURL = os.Getenv("DATABASE_URL")
	}
	if databaseURL == "" {
		t.Skip("skip features integration tests: DATABASE_URL_TEST or DATABASE_URL must be set")
	}

	pool, err := db.Connect(context.Background(), databaseURL)
	if err != nil {
		t.Skipf("skip features integration tests: postgres unavailable (%v)", err)
	}

	if err := db.RunMigrations(context.Background(), pool); err != nil {
		pool.Close()
		t.Fatalf("run migrations: %v", err)
	}

	return pool
}

func uniqueEmail(prefix string) string {
	return prefix + "_" + time.Now().UTC().Format("20060102150405.000000000") + "@accord.test"
}

func cleanupUsers(t *testing.T, pool *pgxpool.Pool, emails []string) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `DELETE FROM users WHERE email = ANY($1)`, emails)
	if err != nil {
		t.Fatalf("cleanup users: %v", err)
	}
}

func TestValidEmail(t *testing.T) {
	for _, ok := range []string{"a@b.co", "first.last+tag@mail.example.org"} {
		if !ValidEmail(ok) {
			t.Errorf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"", "plain", "a@b", "Name <a@b.co>", "a@b.co\r\nBcc: x@y.z", "@b.co"} {
		if ValidEmail(bad) {
			t.Errorf("%q should be invalid", bad)
		}
	}
}
