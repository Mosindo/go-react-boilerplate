// Package media builds and verifies short-lived signed URLs for private
// media (profile photos). Photos are never publicly listable: a URL is only
// handed out by endpoints that already checked the viewer's authorization.
package media

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strconv"
	"time"
)

// Signer signs photo URLs. Expirations are aligned to fixed windows so the
// same photo keeps the same URL for a while, which lets clients cache images.
type Signer struct {
	key    []byte
	window time.Duration
	now    func() time.Time
}

func NewSigner(secret []byte) *Signer {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("meetsme/media-url/v1"))
	return &Signer{key: mac.Sum(nil), window: time.Hour, now: time.Now}
}

// PhotoURL returns a relative URL valid for at least one window.
func (s *Signer) PhotoURL(photoID string) string {
	exp := s.now().Truncate(s.window).Add(2 * s.window).Unix()
	return fmt.Sprintf("/media/photos/%s?e=%d&s=%s", photoID, exp, s.sign(photoID, exp))
}

// Verify checks the signature and expiration and returns the expiry time.
func (s *Signer) Verify(photoID, rawExp, sig string) (time.Time, bool) {
	exp, err := strconv.ParseInt(rawExp, 10, 64)
	if err != nil {
		return time.Time{}, false
	}
	expected := s.sign(photoID, exp)
	if !hmac.Equal([]byte(expected), []byte(sig)) {
		return time.Time{}, false
	}
	expiresAt := time.Unix(exp, 0)
	if !s.now().Before(expiresAt) {
		return time.Time{}, false
	}
	return expiresAt, true
}

func (s *Signer) sign(photoID string, exp int64) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(photoID))
	mac.Write([]byte{0})
	mac.Write([]byte(strconv.FormatInt(exp, 10)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil)[:20])
}
