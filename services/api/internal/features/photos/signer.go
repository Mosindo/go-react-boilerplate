package photos

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"time"
)

// Signer produces expiring signed URLs for photos so that images can be
// loaded by <Image> components without bearer tokens while staying private:
// a URL is only handed out to users allowed to see the profile.
type Signer struct {
	key []byte
	now func() time.Time
}

// NewSigner derives a dedicated key from the application secret.
func NewSigner(appSecret []byte) *Signer {
	mac := hmac.New(sha256.New, appSecret)
	mac.Write([]byte("lueur/photo-url/v1"))
	return &Signer{key: mac.Sum(nil), now: time.Now}
}

// URL returns a relative signed URL. Expiry is aligned on the hour (valid
// between 1 and 2 hours) so URLs stay stable and cacheable within that window.
func (s *Signer) URL(photoID string) string {
	exp := s.now().UTC().Truncate(time.Hour).Add(2 * time.Hour).Unix()
	expStr := strconv.FormatInt(exp, 10)
	return "/media/photos/" + photoID + "?exp=" + expStr + "&sig=" + s.sign(photoID, expStr)
}

// Verify checks a signature and expiry.
func (s *Signer) Verify(photoID, exp, sig string) bool {
	expUnix, err := strconv.ParseInt(exp, 10, 64)
	if err != nil || s.now().Unix() >= expUnix {
		return false
	}
	return hmac.Equal([]byte(sig), []byte(s.sign(photoID, exp)))
}

func (s *Signer) sign(photoID, exp string) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(photoID + "|" + exp))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
