// Package media issues and verifies short-lived signed URLs for private
// media (profile photos). Photos are never publicly listable: a client can
// only fetch an object it received a signed URL for, through an API response
// that already enforced authorization (blocks, visibility, membership).
package media

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/url"
	"strconv"
	"time"
)

// URLTTL is the minimum lifetime of an issued URL. Expirations are aligned on
// a fixed grid so that the same photo keeps the same URL for a while, which
// lets clients cache images.
const URLTTL = time.Hour

type Signer struct {
	key []byte
	now func() time.Time
}

// NewSigner derives a dedicated media key from the application secret so the
// JWT key is never used directly for another purpose.
func NewSigner(appSecret []byte) *Signer {
	mac := hmac.New(sha256.New, appSecret)
	mac.Write([]byte("meetsme/media-url/v1"))
	return &Signer{key: mac.Sum(nil), now: time.Now}
}

func (s *Signer) sign(key string, exp int64) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(key))
	mac.Write([]byte{0})
	mac.Write([]byte(strconv.FormatInt(exp, 10)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// URL returns a relative URL ("/media/...") valid for at least URLTTL.
func (s *Signer) URL(key string) string {
	window := int64(URLTTL.Seconds())
	exp := (s.now().Unix()/window + 2) * window
	q := url.Values{}
	q.Set("exp", strconv.FormatInt(exp, 10))
	q.Set("sig", s.sign(key, exp))
	return "/media/" + key + "?" + q.Encode()
}

// Verify checks the signature and expiry of a media request.
func (s *Signer) Verify(key, expRaw, sig string) bool {
	exp, err := strconv.ParseInt(expRaw, 10, 64)
	if err != nil || exp < s.now().Unix() {
		return false
	}
	expected := s.sign(key, exp)
	return hmac.Equal([]byte(expected), []byte(sig))
}
