package main

import (
	"net/http"
	"sync"
	"testing"
	"time"
)

// Parallel wrong guesses must never exceed the per-code attempt budget.
func TestResetCodeAttemptsAreAtomic(t *testing.T) {
	env := setupEnv(t)
	m := env.register("parallelreset")
	env.expect(env.do(http.MethodPost, "/auth/password/forgot", "", map[string]string{"email": m.Email}), http.StatusAccepted, "forgot")
	code := env.mailer.code(t, m.Email)
	wrong := "000000"
	if code == wrong {
		wrong = "999999"
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			env.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": m.Email, "code": wrong, "password": "Another1234"})
		}()
	}
	wg.Wait()
	env.expect(env.do(http.MethodPost, "/auth/password/reset", "", map[string]string{"email": m.Email, "code": code, "password": "Another1234"}),
		http.StatusBadRequest, "correct code after the attempt budget was burnt")
	if n := env.countRows(`SELECT MAX(attempts) FROM password_reset_codes WHERE user_id = $1`, m.ID); n > 5 {
		t.Fatalf("attempts exceeded the limit: %d", n)
	}
}

func TestRealtimeClosedOnLogoutAndPasswordChange(t *testing.T) {
	env := setupEnv(t)
	m := env.register("wslogout")
	stream := env.listen(t, m.Token)
	env.expect(env.do(http.MethodPost, "/auth/logout", "", map[string]string{"refreshToken": m.Refresh}), http.StatusNoContent, "logout")
	stream.waitClosed(t)

	r := env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": m.Email, "password": testPassword})
	var a, b authResult
	r.decode(t, &a)
	env.do(http.MethodPost, "/auth/login", "", map[string]string{"email": m.Email, "password": testPassword}).decode(t, &b)
	other := env.listen(t, b.AccessToken)
	env.expect(env.do(http.MethodPut, "/me/password", a.AccessToken, map[string]string{"currentPassword": testPassword, "newPassword": "Changed12345"}), http.StatusNoContent, "change password")
	other.waitClosed(t)
}

func TestOutOfRangeInterestIsAValidationError(t *testing.T) {
	env := setupEnv(t)
	m := env.register("interestrange")
	env.expect(env.do(http.MethodPatch, "/profile/me", m.Token, map[string]any{"interestIds": []int{40000}}), http.StatusUnprocessableEntity, "interest id out of smallint range")
}

func (s *eventStream) waitClosed(t *testing.T) {
	t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case _, ok := <-s.ch:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("websocket should have been closed")
		}
	}
}
