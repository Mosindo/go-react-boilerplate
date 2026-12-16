// Package media stores user photos on disk, sanitises uploads and issues
// short-lived signed URLs so photos are never publicly enumerable.
package media

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"time"
)

const (
	urlTTL        = time.Hour
	urlBucketSize = 30 * time.Minute
)

// Signer issues and verifies signed photo URLs.
//
// Access control happens when a URL is issued: the API only returns photo URLs
// for profiles the requester is allowed to see. URLs expire after at most ~1h30,
// and the expiry is bucketed so the same URL is reused for caching.
type Signer struct {
	key []byte
	now func() time.Time
}

// NewSigner derives a dedicated key from the application secret so media
// signatures can never be confused with JWTs.
func NewSigner(appSecret []byte) *Signer {
	mac := hmac.New(sha256.New, appSecret)
	mac.Write([]byte("media-url-v1"))
	return &Signer{key: mac.Sum(nil), now: time.Now}
}

// PhotoURL returns the relative URL of a photo, valid for at least one hour.
func (s *Signer) PhotoURL(photoID string) string {
	exp := s.now().Add(urlTTL).Truncate(urlBucketSize).Add(urlBucketSize).Unix()
	expStr := strconv.FormatInt(exp, 10)
	return "/media/photos/" + photoID + "?exp=" + expStr + "&sig=" + s.sign(photoID, expStr)
}

// Verify checks the signature and expiry of a photo URL.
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
	mac.Write([]byte(photoID))
	mac.Write([]byte{0})
	mac.Write([]byte(exp))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
