// Package media signs short-lived URLs for protected media (profile photos).
// Authorization happens when a URL is issued (only to viewers allowed to see the
// profile); the signature then lets any HTTP image loader fetch the bytes without
// attaching bearer tokens. URLs expire, and expiry is bucketed so a URL is stable
// for a while, which keeps client-side image caches effective.
package media

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"time"
)

const (
	bucket   = time.Hour
	validity = time.Hour
)

type Signer struct {
	key []byte
	now func() time.Time
}

// NewSigner derives a dedicated signing key from the application secret.
func NewSigner(appSecret []byte) *Signer {
	mac := hmac.New(sha256.New, appSecret)
	mac.Write([]byte("media-url-signing-v1"))
	return &Signer{key: mac.Sum(nil), now: time.Now}
}

// PhotoURL returns a relative URL (prefix with the API base URL on clients).
func (s *Signer) PhotoURL(photoID string) string {
	exp := s.now().Truncate(bucket).Add(bucket + validity).Unix()
	expStr := strconv.FormatInt(exp, 10)
	return "/media/photos/" + photoID + "?exp=" + expStr + "&sig=" + s.sign(photoID, expStr)
}

func (s *Signer) Verify(photoID, expStr, sig string) bool {
	exp, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || s.now().Unix() > exp {
		return false
	}
	expected := s.sign(photoID, expStr)
	return hmac.Equal([]byte(expected), []byte(sig))
}

func (s *Signer) sign(photoID, exp string) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(photoID + "|" + exp))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
