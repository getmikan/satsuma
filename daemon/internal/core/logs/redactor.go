package logs

import (
	"regexp"
	"strings"
)

// Redacted replaces every secret in a line.
const Redacted = "[REDACTED]"

// minSecretLen keeps short strings ("ok", "true") from being treated as
// secrets and blanking unrelated text.
const minSecretLen = 8

var (
	ageKeyRE = regexp.MustCompile(`AGE-SECRET-KEY-1[0-9A-Z]+`)
	bearerRE = regexp.MustCompile(`(?i)\bbearer\s+[A-Za-z0-9._~+/=-]+`)
	paramRE  = regexp.MustCompile(`(?i)\b(token|secret|password|passwd|uuid|key)=([^&\s"']+)`)
	// urlRE splits a URL into scheme, authority and the rest; the authority
	// may carry userinfo (share links put the credential there).
	urlRE = regexp.MustCompile(`(?i)\b([a-z][a-z0-9+.-]*)://([^/?#\s"'<>]*)([^\s"'<>]*)`)
)

// Redactor removes secrets from log text: the configured secrets (the
// Citrus controller secret), age keys, bearer tokens, credential parameters
// and everything of a URL but its scheme and host (subscription URLs and
// share links carry their credentials in the path, query or userinfo).
type Redactor struct {
	secrets []string
}

// NewRedactor returns a redactor of the given secrets; short or empty ones
// are ignored.
func NewRedactor(secrets ...string) *Redactor {
	r := &Redactor{}
	for _, s := range secrets {
		if len(s) >= minSecretLen {
			r.secrets = append(r.secrets, s)
		}
	}
	return r
}

// Redact returns text with the secrets replaced.
func (r *Redactor) Redact(text string) string {
	for _, secret := range r.secrets {
		text = strings.ReplaceAll(text, secret, Redacted)
	}
	text = ageKeyRE.ReplaceAllString(text, Redacted)
	text = bearerRE.ReplaceAllString(text, "Bearer "+Redacted)
	text = urlRE.ReplaceAllStringFunc(text, redactURL)
	return paramRE.ReplaceAllString(text, "${1}="+Redacted)
}

func redactURL(raw string) string {
	parts := urlRE.FindStringSubmatch(raw)
	scheme, authority, rest := parts[1], parts[2], parts[3]
	if at := strings.LastIndexByte(authority, '@'); at >= 0 {
		authority = authority[at+1:]
	}
	if rest == "" || rest == "/" {
		return scheme + "://" + authority + rest
	}
	return scheme + "://" + authority + "/" + Redacted
}
