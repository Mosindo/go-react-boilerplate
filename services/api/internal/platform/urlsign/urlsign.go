// Package urlsign issues short-lived HMAC-signed URLs for private media.
// Authorization happens when the API decides to include a URL in a response;
// the signature then lets image components fetch the bytes without headers.
package urlsign

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"time"
)

type Signer struct {
	key    []byte
	ttl    time.Duration
	bucket time.Duration
	now    func() time.Time
}

// New derives a dedicated signing key from secret so URL signatures can never
// be confused with JWT signatures.
func New(secret []byte, ttl time.Duration) *Signer {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("lueur/media-url/v1"))
	return &Signer{key: mac.Sum(nil), ttl: ttl, bucket: 15 * time.Minute, now: time.Now}
}

// Sign returns the expiry (unix seconds) and signature for resource id.
// Expiries are rounded up to a bucket boundary so URLs stay stable for a
// while, which lets clients cache images.
func (s *Signer) Sign(id string) (int64, string) {
	exp := s.now().Add(s.ttl).Truncate(s.bucket).Add(s.bucket).Unix()
	return exp, s.sig(id, exp)
}

// Verify checks signature and expiry in constant time.
func (s *Signer) Verify(id, expRaw, sig string) bool {
	exp, err := strconv.ParseInt(expRaw, 10, 64)
	if err != nil || s.now().Unix() > exp {
		return false
	}
	expected := s.sig(id, exp)
	return hmac.Equal([]byte(expected), []byte(sig))
}

func (s *Signer) sig(id string, exp int64) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(id))
	mac.Write([]byte{0})
	mac.Write([]byte(strconv.FormatInt(exp, 10)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
