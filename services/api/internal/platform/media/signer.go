package media

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strconv"
	"time"
)

// Signer issues and verifies expiring photo URLs. URLs are only handed out
// in responses the viewer is authorised to see (own profile, discovery,
// matches), so possession of a valid URL is the access check. Expiry is
// aligned on hour boundaries so URLs stay stable (and cacheable) for a while.
type Signer struct {
	key []byte
	ttl time.Duration
	now func() time.Time
}

// NewSigner derives a dedicated signing key from the application secret.
func NewSigner(secret []byte, ttl time.Duration) *Signer {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("media-url-signing-v1"))
	if ttl < time.Hour {
		ttl = time.Hour
	}
	return &Signer{key: mac.Sum(nil), ttl: ttl, now: time.Now}
}

func (s *Signer) sign(photoID string, exp int64) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(photoID))
	mac.Write([]byte{'.'})
	mac.Write([]byte(strconv.FormatInt(exp, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}

// PhotoURL returns a relative URL (clients prefix their API base URL).
func (s *Signer) PhotoURL(photoID string) string {
	exp := s.now().Add(s.ttl).Truncate(time.Hour).Add(time.Hour).Unix()
	q := url.Values{}
	q.Set("exp", strconv.FormatInt(exp, 10))
	q.Set("sig", s.sign(photoID, exp))
	return "/media/photos/" + photoID + "?" + q.Encode()
}

// Verify checks the signature and expiry of a photo URL.
func (s *Signer) Verify(photoID, expRaw, sig string) bool {
	exp, err := strconv.ParseInt(expRaw, 10, 64)
	if err != nil || s.now().Unix() > exp {
		return false
	}
	expected := s.sign(photoID, exp)
	return hmac.Equal([]byte(expected), []byte(sig))
}
