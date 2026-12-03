package storage

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strconv"
	"time"
)

// URLSigner produces short-lived signed URLs for private media so images can
// be loaded by any client (<img>, native image views) without exposing a
// bearer token, while staying unguessable and expiring.
type URLSigner struct {
	key    []byte
	bucket time.Duration
	now    func() time.Time
}

// NewURLSigner derives a dedicated signing key from the server secret.
func NewURLSigner(secret []byte) *URLSigner {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("media-url-signing-v1"))
	return &URLSigner{key: mac.Sum(nil), bucket: 6 * time.Hour, now: time.Now}
}

// URL returns a relative URL valid for 6 to 12 hours. Expiry is aligned on a
// fixed bucket so the same photo keeps the same URL for a while, which lets
// clients cache images efficiently.
func (s *URLSigner) URL(key string) string {
	now := s.now().Unix()
	b := int64(s.bucket.Seconds())
	exp := (now/b + 2) * b
	values := url.Values{}
	values.Set("exp", strconv.FormatInt(exp, 10))
	values.Set("sig", s.sign(key, exp))
	return "/media/" + key + "?" + values.Encode()
}

// Verify checks signature and expiry.
func (s *URLSigner) Verify(key, expRaw, sig string) bool {
	exp, err := strconv.ParseInt(expRaw, 10, 64)
	if err != nil || exp < s.now().Unix() {
		return false
	}
	expected := s.sign(key, exp)
	return hmac.Equal([]byte(expected), []byte(sig))
}

func (s *URLSigner) sign(key string, exp int64) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(key))
	mac.Write([]byte{0})
	mac.Write([]byte(strconv.FormatInt(exp, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}
