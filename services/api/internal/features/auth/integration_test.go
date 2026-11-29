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
	return prefix + "_" + time.Now().UTC().Format("20060102150405.000000000") + "@boilerplate.test"
}

func cleanupUsers(t *testing.T, pool *pgxpool.Pool, emails []string) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `DELETE FROM users WHERE email = ANY($1)`, emails)
	if err != nil {
		t.Fatalf("cleanup users: %v", err)
	}
}

type captureMailer struct {
	messages []mailer.Message
}

func (m *captureMailer) Send(_ context.Context, msg mailer.Message) error {
	m.messages = append(m.messages, msg)
	return nil
}

var codePattern = regexp.MustCompile(`\b(\d{6})\b`)

func TestPasswordResetFlow(t *testing.T) {
	pool := setupFeaturesTestDB(t)
	defer pool.Close()

	outbox := &captureMailer{}
	svc := NewService(NewPGRepository(pool), []byte("services-test-secret")).WithMailer(outbox)
	email := uniqueEmail("reset")
	defer cleanupUsers(t, pool, []string{email})
	ctx := context.Background()

	if _, _, err := svc.Register(ctx, email, "Password123", "", ""); err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := svc.RequestPasswordReset(ctx, "unknown_"+email); err != nil {
		t.Fatalf("unknown email must not error: %v", err)
	}
	if len(outbox.messages) != 0 {
		t.Fatalf("no email should be sent for unknown accounts")
	}
	if err := svc.RequestPasswordReset(ctx, email); err != nil {
		t.Fatalf("request reset: %v", err)
	}
	if len(outbox.messages) != 1 {
		t.Fatalf("expected one email, got %d", len(outbox.messages))
	}
	code := codePattern.FindString(outbox.messages[0].Body)
	if code == "" {
		t.Fatalf("no code in email body")
	}
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	if err := svc.ResetPassword(ctx, email, wrong, "NewPassword456"); !errors.Is(err, ErrInvalidResetCode) {
		t.Fatalf("expected invalid code, got %v", err)
	}
	if err := svc.ResetPassword(ctx, email, code, "short"); !errors.Is(err, ErrWeakPassword) {
		t.Fatalf("expected weak password, got %v", err)
	}
	if err := svc.ResetPassword(ctx, email, code, "NewPassword456"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if err := svc.ResetPassword(ctx, email, code, "NewPassword789"); !errors.Is(err, ErrInvalidResetCode) {
		t.Fatalf("code must be single use, got %v", err)
	}
	if _, _, err := svc.Login(ctx, email, "Password123", "", ""); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("old password must stop working, got %v", err)
	}
	if _, _, err := svc.Login(ctx, email, "NewPassword456", "", ""); err != nil {
		t.Fatalf("login with new password: %v", err)
	}
}

func TestPasswordResetAttemptLimit(t *testing.T) {
	pool := setupFeaturesTestDB(t)
	defer pool.Close()

	outbox := &captureMailer{}
	svc := NewService(NewPGRepository(pool), []byte("services-test-secret")).WithMailer(outbox)
	email := uniqueEmail("resetlimit")
	defer cleanupUsers(t, pool, []string{email})
	ctx := context.Background()

	if _, _, err := svc.Register(ctx, email, "Password123", "", ""); err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := svc.RequestPasswordReset(ctx, email); err != nil {
		t.Fatal(err)
	}
	code := codePattern.FindString(outbox.messages[0].Body)
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	for i := 0; i < maxResetCodeAttempts; i++ {
		_ = svc.ResetPassword(ctx, email, wrong, "NewPassword456")
	}
	if err := svc.ResetPassword(ctx, email, code, "NewPassword456"); !errors.Is(err, ErrInvalidResetCode) {
		t.Fatalf("code must be locked after too many attempts, got %v", err)
	}
}

func TestDeleteAccountRequiresPassword(t *testing.T) {
	pool := setupFeaturesTestDB(t)
	defer pool.Close()

	svc := NewService(NewPGRepository(pool), []byte("services-test-secret"))
	email := uniqueEmail("delete")
	defer cleanupUsers(t, pool, []string{email})
	ctx := context.Background()

	_, user, err := svc.Register(ctx, email, "Password123", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteAccount(ctx, user.ID, "WrongPassword1"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected invalid credentials, got %v", err)
	}
	if err := svc.DeleteAccount(ctx, user.ID, "Password123"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := svc.Me(ctx, user.ID); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("user must be gone, got %v", err)
	}
}

func TestPasswordResetConcurrentGuessesAreCapped(t *testing.T) {
	pool := setupFeaturesTestDB(t)
	defer pool.Close()

	outbox := &captureMailer{}
	svc := NewService(NewPGRepository(pool), []byte("services-test-secret")).WithMailer(outbox)
	email := uniqueEmail("resetrace")
	defer cleanupUsers(t, pool, []string{email})
	ctx := context.Background()
	if _, _, err := svc.Register(ctx, email, "Password123", "", ""); err != nil {
		t.Fatal(err)
	}
	if err := svc.RequestPasswordReset(ctx, email); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	for i := 0; i < 20; i++ {
		go func() {
			_ = svc.ResetPassword(ctx, email, "999999x"[:6], "NewPassword456")
			done <- struct{}{}
		}()
	}
	for i := 0; i < 20; i++ {
		<-done
	}
	var attempts int
	if err := pool.QueryRow(ctx, `
		SELECT pr.attempts FROM password_resets pr JOIN users u ON u.id = pr.user_id
		WHERE u.email = $1 ORDER BY pr.created_at DESC LIMIT 1`, email).Scan(&attempts); err != nil {
		t.Fatal(err)
	}
	if attempts > maxResetCodeAttempts {
		t.Fatalf("attempts must be capped at %d, got %d", maxResetCodeAttempts, attempts)
	}
}
