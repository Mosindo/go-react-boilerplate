// Package media builds and verifies signed, expiring URLs for stored photos.
//
// Photos are never publicly listable: a URL is only handed out by endpoints
// that already authorised the viewer, and it expires. Expiry is aligned to
// fixed windows so URLs stay stable (and cacheable) for a while.
package media

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

const window = 6 * time.Hour

// Signer creates and checks HMAC signatures for media keys.
type Signer struct {
	secret []byte
	now    func() time.Time
}

// NewSigner returns a signer. The secret must be private to the server.
func NewSigner(secret []byte) *Signer {
	return &Signer{secret: secret, now: time.Now}
}

// DeriveSecret derives a dedicated media key from another secret so the JWT
// secret is never used directly for a second purpose.
func DeriveSecret(base []byte) []byte {
	mac := hmac.New(sha256.New, base)
	mac.Write([]byte("meetsme/media-url-signing/v1"))
	return mac.Sum(nil)
}

func (s *Signer) signature(key string, exp int64) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(key))
	mac.Write([]byte{0})
	mac.Write([]byte(strconv.FormatInt(exp, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}

// URL returns an absolute signed URL for key, valid between one and two windows.
func (s *Signer) URL(baseURL, key string) string {
	now := s.now().UTC()
	exp := now.Truncate(window).Add(2 * window).Unix()
	q := url.Values{}
	q.Set("exp", strconv.FormatInt(exp, 10))
	q.Set("sig", s.signature(key, exp))
	return baseURL + "/media/" + url.PathEscape(key) + "?" + q.Encode()
}

// Verify checks a signature and expiry.
func (s *Signer) Verify(key, expRaw, sig string) bool {
	exp, err := strconv.ParseInt(expRaw, 10, 64)
	if err != nil {
		return false
	}
	if s.now().Unix() > exp {
		return false
	}
	expected := s.signature(key, exp)
	return hmac.Equal([]byte(expected), []byte(sig))
}

// URLFunc maps a storage key to a viewer-facing URL.
type URLFunc func(key string) string

// Resolver builds signed URLs relative to the public API base URL.
type Resolver struct {
	Signer        *Signer
	PublicBaseURL string
}

// For returns a URLFunc for the current request. When PUBLIC_BASE_URL is not
// configured the request host is used, which is what local development and
// LAN device testing need.
func (r Resolver) For(c *gin.Context) URLFunc {
	base := r.PublicBaseURL
	if base == "" {
		scheme := "http"
		if c.Request.TLS != nil {
			scheme = "https"
		}
		base = scheme + "://" + c.Request.Host
	}
	return func(key string) string {
		return r.Signer.URL(base, key)
	}
}
