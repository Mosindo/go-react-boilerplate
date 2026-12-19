// Package media issues short-lived signed URLs for private photos.
//
// Photos are never publicly listable: the API only hands out a signed URL to
// users allowed to see a profile. URLs expire, and the expiry is aligned on
// hour boundaries so that a URL stays stable (and cacheable) for at least an
// hour.
package media

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"time"
)

type Signer struct {
	key []byte
	now func() time.Time
}

func NewSigner(secret []byte) *Signer {
	// Derive a dedicated key so media signatures can never be confused with JWTs.
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("lueur/media-url/v1"))
	return &Signer{key: mac.Sum(nil), now: time.Now}
}

func (s *Signer) signature(photoID string, exp int64) string {
	mac := hmac.New(sha256.New, s.key)
	fmt.Fprintf(mac, "%s:%d", photoID, exp)
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// URL returns the relative signed path for a photo.
func (s *Signer) URL(photoID string) string {
	exp := s.now().UTC().Truncate(time.Hour).Add(2 * time.Hour).Unix()
	return fmt.Sprintf("/media/photos/%s?exp=%d&sig=%s", photoID, exp, s.signature(photoID, exp))
}

func (s *Signer) Verify(photoID, expRaw, sig string) bool {
	exp, err := strconv.ParseInt(expRaw, 10, 64)
	if err != nil || s.now().Unix() > exp {
		return false
	}
	expected := s.signature(photoID, exp)
	return subtle.ConstantTimeCompare([]byte(expected), []byte(sig)) == 1
}
