// Package media issues short-lived signed URLs for private photos. Access
// control happens when a URL is issued (only to viewers allowed to see the
// photo); the photo endpoint then only has to verify the signature.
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
	ttl    time.Duration
	bucket time.Duration
}

// NewSigner derives a dedicated signing key from the application secret so the
// JWT key is never used directly for another purpose.
func NewSigner(secret []byte) *Signer {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("photo-url-signing-v1"))
	return &Signer{key: mac.Sum(nil), ttl: time.Hour, bucket: 15 * time.Minute}
}

// PhotoURL returns a relative URL valid for at least ttl. Expiry is rounded up
// to a bucket boundary so URLs stay stable (and cacheable) for a while.
func (s *Signer) PhotoURL(photoID string, now time.Time) string {
	exp := now.Add(s.ttl).Truncate(s.bucket).Add(s.bucket).Unix()
	expStr := strconv.FormatInt(exp, 10)
	return "/photos/" + photoID + "?exp=" + expStr + "&sig=" + s.sign(photoID, expStr)
}

func (s *Signer) Verify(photoID, exp, sig string, now time.Time) bool {
	expUnix, err := strconv.ParseInt(exp, 10, 64)
	if err != nil || now.Unix() > expUnix {
		return false
	}
	expected := s.sign(photoID, exp)
	return hmac.Equal([]byte(expected), []byte(sig))
}

func (s *Signer) sign(photoID, exp string) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(photoID))
	mac.Write([]byte{0})
	mac.Write([]byte(exp))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
