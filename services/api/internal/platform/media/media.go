// Package media signs and verifies short-lived photo URLs. Photos are never listed publicly:
// clients only receive URLs produced for profiles they are allowed to see.
package media

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/url"
	"strconv"
	"time"
)

// bucket keeps URLs stable for an hour so clients can cache images; a URL stays valid 1-2h.
const bucket = time.Hour

type Signer struct {
	key []byte
	now func() time.Time
}

func NewSigner(secret []byte) *Signer {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("media-url-signing"))
	return &Signer{key: mac.Sum(nil), now: time.Now}
}

// URL returns the API-relative signed path for a storage key.
func (s *Signer) URL(storageKey string) string {
	exp := (s.now().Unix()/int64(bucket.Seconds()) + 2) * int64(bucket.Seconds())
	expStr := strconv.FormatInt(exp, 10)
	q := url.Values{}
	q.Set("exp", expStr)
	q.Set("sig", s.signature(storageKey, expStr))
	return "/media/" + storageKey + "?" + q.Encode()
}

// Verify checks the signature and expiry of a media request.
func (s *Signer) Verify(storageKey, exp, sig string) bool {
	expUnix, err := strconv.ParseInt(exp, 10, 64)
	if err != nil || s.now().Unix() > expUnix {
		return false
	}
	expected := s.signature(storageKey, exp)
	return hmac.Equal([]byte(expected), []byte(sig))
}

func (s *Signer) signature(storageKey, exp string) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(storageKey + "|" + exp))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))[:32]
}
