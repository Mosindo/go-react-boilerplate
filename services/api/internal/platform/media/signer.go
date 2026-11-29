// Package media issues short-lived signed URLs for private media (photos), so
// images can be loaded by <Image> components without exposing bearer tokens
// and without making photos publicly enumerable.
package media

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"time"
)

type Signer struct {
	key    []byte
	window time.Duration
	now    func() time.Time
}

// NewSigner derives a dedicated signing key from the application secret so a
// leaked media signature can never be used as a JWT signature and vice versa.
func NewSigner(secret []byte, window time.Duration) *Signer {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("media-url-signing-v1"))
	return &Signer{key: mac.Sum(nil), window: window, now: time.Now}
}

// PhotoURL returns a relative URL valid for at least one window. Expiry is
// aligned to window boundaries so the same URL is reused across requests and
// stays cacheable on the client.
func (s *Signer) PhotoURL(photoID string) string {
	now := s.now().Unix()
	w := int64(s.window.Seconds())
	exp := (now/w + 2) * w
	return "/media/photos/" + photoID + "?exp=" + strconv.FormatInt(exp, 10) + "&sig=" + s.sign(photoID, exp)
}

// Verify checks a signature and that it has not expired.
func (s *Signer) Verify(photoID, expRaw, sig string) bool {
	exp, err := strconv.ParseInt(expRaw, 10, 64)
	if err != nil || exp < s.now().Unix() {
		return false
	}
	expected := s.sign(photoID, exp)
	return hmac.Equal([]byte(expected), []byte(sig))
}

func (s *Signer) sign(photoID string, exp int64) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(photoID))
	mac.Write([]byte{0})
	mac.Write([]byte(strconv.FormatInt(exp, 10)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
