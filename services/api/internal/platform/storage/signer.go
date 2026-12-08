package storage

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"time"
)

// URLSigner issues short-lived HMAC signatures for media URLs so that files can
// be loaded by image components without exposing bearer tokens, while still
// being unguessable and expiring. Expiry is aligned on fixed windows so a URL
// stays identical (and therefore cacheable) for a while.
type URLSigner struct {
	key    []byte
	window time.Duration
}

func NewURLSigner(secret []byte, window time.Duration) *URLSigner {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("media-url-signing-v1"))
	return &URLSigner{key: mac.Sum(nil), window: window}
}

// Sign returns the expiry timestamp and signature for a resource id.
func (s *URLSigner) Sign(resourceID string, now time.Time) (int64, string) {
	windowSecs := int64(s.window / time.Second)
	exp := (now.Unix()/windowSecs + 2) * windowSecs
	return exp, s.signature(resourceID, exp)
}

func (s *URLSigner) Verify(resourceID string, exp int64, signature string, now time.Time) bool {
	if exp < now.Unix() {
		return false
	}
	expected := s.signature(resourceID, exp)
	return hmac.Equal([]byte(expected), []byte(signature))
}

func (s *URLSigner) signature(resourceID string, exp int64) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(resourceID))
	mac.Write([]byte{':'})
	mac.Write([]byte(strconv.FormatInt(exp, 10)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// PhotoURL returns the relative, signed URL clients use to load a photo.
func (s *URLSigner) PhotoURL(photoID string, now time.Time) string {
	exp, sig := s.Sign(photoID, now)
	return "/media/photos/" + photoID + "?exp=" + strconv.FormatInt(exp, 10) + "&sig=" + sig
}
