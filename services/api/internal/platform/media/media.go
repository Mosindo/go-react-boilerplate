// Package media turns private photo identifiers into short-lived signed URLs.
package media

import (
	"fmt"
	"net/url"
	"strings"

	"example.com/api/internal/platform/urlsign"
	"github.com/gin-gonic/gin"
)

type URLs struct {
	signer    *urlsign.Signer
	publicURL string
}

func NewURLs(signer *urlsign.Signer, publicURL string) *URLs {
	return &URLs{signer: signer, publicURL: strings.TrimRight(publicURL, "/")}
}

// Photo returns a signed URL for photoID, valid for the signer TTL.
func (u *URLs) Photo(c *gin.Context, photoID string) string {
	exp, sig := u.signer.Sign(photoID)
	return fmt.Sprintf("%s/media/photos/%s?exp=%d&sig=%s", u.base(c), photoID, exp, url.QueryEscape(sig))
}

// VerifyPhoto validates a signed photo request.
func (u *URLs) VerifyPhoto(photoID, exp, sig string) bool {
	return u.signer.Verify(photoID, exp, sig)
}

func (u *URLs) base(c *gin.Context) string {
	if u.publicURL != "" {
		return u.publicURL
	}
	scheme := "http"
	if c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + c.Request.Host
}
