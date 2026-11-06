package username

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
)

var (
	ErrInvalid   = errors.New("invalid username")
	ErrReserved  = errors.New("reserved username")
	ErrConsecutiveDots = errors.New("invalid username")
)

var validPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9_.]*[a-z0-9])?$`)

var reserved = map[string]struct{}{
	"admin": {}, "administrator": {}, "parity": {}, "support": {}, "help": {},
	"root": {}, "system": {}, "mod": {}, "moderator": {}, "staff": {},
	"official": {}, "security": {}, "api": {}, "www": {}, "mail": {},
}

var abuseSubstrings = []string{
	"nigger", "nigga", "faggot", "retard", "kike", "chink",
}

// Normalize returns canonical stored form or error.
func Normalize(raw string) (string, error) {
	s := strings.TrimSpace(strings.ToLower(raw))
	if len(s) < 3 || len(s) > 20 {
		return "", ErrInvalid
	}
	for _, r := range s {
		if r > unicode.MaxASCII || !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '_') {
			return "", ErrInvalid
		}
	}
	if strings.HasPrefix(s, ".") || strings.HasSuffix(s, ".") ||
		strings.HasPrefix(s, "_") || strings.HasSuffix(s, "_") {
		return "", ErrInvalid
	}
	if strings.Contains(s, "..") {
		return "", ErrConsecutiveDots
	}
	if !validPattern.MatchString(s) {
		return "", ErrInvalid
	}
	if _, ok := reserved[s]; ok {
		return "", ErrReserved
	}
	for _, bad := range abuseSubstrings {
		if strings.Contains(s, bad) {
			return "", ErrInvalid
		}
	}
	return s, nil
}
