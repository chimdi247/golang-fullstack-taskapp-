package handlers

import (
	"net/mail"
	"strings"
)

const maxEmailLength = 254

// normalizeEmail lower-cases and validates an e-mail address. It returns false for anything that is not a plain
// "user@domain.tld" address (display names such as "Bob <bob@x.com>" are rejected).
func normalizeEmail(raw string) (string, bool) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" || len(email) > maxEmailLength {
		return "", false
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", false
	}
	at := strings.LastIndex(email, "@")
	if at < 1 || !strings.Contains(email[at+1:], ".") {
		return "", false
	}
	return email, true
}
