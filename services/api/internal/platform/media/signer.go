// Package media issues short-lived signed URLs for private photos. A URL is only handed out
// to viewers the API has already authorized, so the file endpoint needs no bearer token
// (which <Image> components cannot reliably send) while remaining unguessable and expiring.
package media

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strconv"
	"time"
)

const urlLifetime = 2 * time.Hour

type Signer struct {
	key []byte
	now func() time.Time
}

// NewSigner derives a dedicated media key from the application secret so that media
// signatures can never be confused with JWT signatures.
func NewSigner(appSecret []byte) *Signer {
	mac := hmac.New(sha256.New, appSecret)
	mac.Write([]byte("lueur/media-url/v1"))
	return &Signer{key: mac.Sum(nil), now: time.Now}
}

// PhotoURL returns a relative signed URL. Expiry is bucketed to the hour so URLs stay
// stable (and cacheable by clients) for a while instead of changing on every request.
func (s *Signer) PhotoURL(photoID string) string {
	exp := s.now().Add(urlLifetime).Truncate(time.Hour).Unix()
	return fmt.Sprintf("/media/photos/%s?exp=%d&sig=%s", photoID, exp, s.sign(photoID, exp))
}

func (s *Signer) Verify(photoID, expRaw, sig string) bool {
	exp, err := strconv.ParseInt(expRaw, 10, 64)
	if err != nil || s.now().Unix() > exp {
		return false
	}
	expected := s.sign(photoID, exp)
	return hmac.Equal([]byte(expected), []byte(sig))
}

func (s *Signer) sign(photoID string, exp int64) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(photoID))
	mac.Write([]byte{0})
	mac.Write([]byte(strconv.FormatInt(exp, 10)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
