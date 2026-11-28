package storage

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/url"
	"strconv"
	"time"
)

// Signer issues and verifies expiring media URLs. Expirations are aligned on
// fixed windows so that the same photo keeps the same URL for a while, which
// lets clients cache images instead of re-downloading them on every request.
type Signer struct {
	key    []byte
	window time.Duration
	now    func() time.Time
}

// NewSigner derives a dedicated signing key from the application secret.
func NewSigner(appSecret []byte, window time.Duration) *Signer {
	mac := hmac.New(sha256.New, appSecret)
	mac.Write([]byte("braise/media-url/v1"))
	return &Signer{key: mac.Sum(nil), window: window, now: time.Now}
}

// URL returns a relative signed URL for key, valid for at least one window.
func (s *Signer) URL(key string) string {
	if key == "" {
		return ""
	}
	windowSeconds := int64(s.window.Seconds())
	exp := (s.now().Unix()/windowSeconds + 2) * windowSeconds
	q := url.Values{}
	q.Set("exp", strconv.FormatInt(exp, 10))
	q.Set("sig", s.sign(key, exp))
	return "/media/" + key + "?" + q.Encode()
}

// Verify checks signature and expiry.
func (s *Signer) Verify(key, expRaw, sig string) bool {
	exp, err := strconv.ParseInt(expRaw, 10, 64)
	if err != nil || s.now().Unix() > exp {
		return false
	}
	expected := s.sign(key, exp)
	return hmac.Equal([]byte(expected), []byte(sig))
}

func (s *Signer) sign(key string, exp int64) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(key))
	mac.Write([]byte{0})
	mac.Write([]byte(strconv.FormatInt(exp, 10)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
