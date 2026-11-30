// Package media signs and verifies short-lived URLs for user photos. Access
// control happens when the API decides to return a photo URL (blocks,
// visibility...); the signature then proves the URL was issued by the API.
package media

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/url"
	"strconv"
	"time"
)

const (
	// URLs are bucketed per hour so the same photo keeps the same URL for a
	// while, which lets clients cache images efficiently.
	bucket   = time.Hour
	validity = 2 * time.Hour
)

type Signer struct {
	key []byte
	now func() time.Time
}

// NewSigner derives a dedicated media key from the application secret so the
// JWT signing key is never used directly for another purpose.
func NewSigner(secret []byte) *Signer {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("media-url-signing-v1"))
	return &Signer{key: mac.Sum(nil), now: time.Now}
}

// PhotoURL returns a relative signed URL for the given stored file name.
func (s *Signer) PhotoURL(file string) string {
	exp := s.now().Truncate(bucket).Add(validity).Unix()
	q := url.Values{}
	q.Set("exp", strconv.FormatInt(exp, 10))
	q.Set("sig", s.sign(file, exp))
	return "/media/photos/" + file + "?" + q.Encode()
}

// Verify checks the signature and expiry for a file.
func (s *Signer) Verify(file, expRaw, sig string) bool {
	exp, err := strconv.ParseInt(expRaw, 10, 64)
	if err != nil || s.now().Unix() > exp {
		return false
	}
	expected := s.sign(file, exp)
	return hmac.Equal([]byte(expected), []byte(sig))
}

func (s *Signer) sign(file string, exp int64) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(file))
	mac.Write([]byte{0})
	mac.Write([]byte(strconv.FormatInt(exp, 10)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil)[:20])
}
