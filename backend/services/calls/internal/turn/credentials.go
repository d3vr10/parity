package turn

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"strings"
	"time"
)

// MintCredentials returns time-limited TURN username/password for coturn use-auth-secret.
func MintCredentials(secret string, ttl time.Duration) (username, credential string, expiresAt time.Time) {
	expiresAt = time.Now().Add(ttl)
	username = fmt.Sprintf("%d:parity", expiresAt.Unix())
	mac := hmac.New(sha1.New, []byte(secret))
	_, _ = mac.Write([]byte(username))
	credential = base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return username, credential, expiresAt
}

func ParseURLs(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
