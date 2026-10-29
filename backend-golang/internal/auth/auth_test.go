package auth

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

func TestValidatePassword(t *testing.T) {
	cases := []struct {
		name     string
		password string
		ok       bool
	}{
		{"valid", "Passw0rd!", true},
		{"valid unicode letters", "pässwörd9", true},
		{"too short", "a1b2c3", false},
		{"no digit", "onlyletters", false},
		{"no letter", "12345678", false},
		{"empty", "", false},
		{"exactly 72 bytes", strings.Repeat("a", 71) + "1", true},
		{"73 bytes (bcrypt would truncate)", strings.Repeat("a", 72) + "1", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidatePassword(tc.password)
			if tc.ok && err != nil {
				t.Fatalf("expected %q to be accepted, got %v", tc.password, err)
			}
			if !tc.ok && err == nil {
				t.Fatalf("expected %q to be rejected", tc.password)
			}
		})
	}
}

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("Passw0rd!", 4)
	if err != nil {
		t.Fatal(err)
	}
	if hash == "Passw0rd!" || !strings.HasPrefix(hash, "$2") {
		t.Fatalf("password must be stored as a bcrypt hash, got %q", hash)
	}
	if !CheckPassword(hash, "Passw0rd!") {
		t.Fatal("correct password rejected")
	}
	if CheckPassword(hash, "passw0rd!") {
		t.Fatal("wrong password accepted")
	}
	other, _ := HashPassword("Passw0rd!", 4)
	if other == hash {
		t.Fatal("hashes must be salted (two hashes of the same password must differ)")
	}
}

func TestResetToken(t *testing.T) {
	token, hash, err := NewResetToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(token) != 64 {
		t.Fatalf("expected a 64 char hex token, got %d chars", len(token))
	}
	if hash == token || hash != HashResetToken(token) {
		t.Fatal("stored value must be the SHA-256 of the token, not the token itself")
	}
	token2, _, _ := NewResetToken()
	if token == token2 {
		t.Fatal("tokens must be random")
	}
}

func newManager() *TokenManager {
	return NewTokenManager([]byte("0123456789abcdef0123456789abcdef"), "taskapp", time.Hour)
}

func TestJWTRoundTrip(t *testing.T) {
	m := newManager()
	token, expires, err := m.Issue("user-1", "a@b.com", 3)
	if err != nil {
		t.Fatal(err)
	}
	if time.Until(expires) < 59*time.Minute {
		t.Fatalf("unexpected expiry %v", expires)
	}
	claims, err := m.Verify(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Subject != "user-1" || claims.Email != "a@b.com" || claims.TokenVersion != 3 || claims.Issuer != "taskapp" {
		t.Fatalf("unexpected claims %+v", claims)
	}
}

func TestJWTExpired(t *testing.T) {
	m := newManager()
	past := time.Now().Add(-2 * time.Hour)
	m.SetClock(func() time.Time { return past })
	token, _, _ := m.Issue("user-1", "a@b.com", 0)

	m.SetClock(time.Now)
	if _, err := m.Verify(token); err != ErrExpiredToken {
		t.Fatalf("expected ErrExpiredToken, got %v", err)
	}
}

func TestJWTRejectsTampering(t *testing.T) {
	m := newManager()
	token, _, _ := m.Issue("user-1", "a@b.com", 0)
	parts := strings.Split(token, ".")

	// swap the payload for another user but keep the old signature
	forged := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"admin","iss":"taskapp","exp":9999999999}`))
	if _, err := m.Verify(parts[0] + "." + forged + "." + parts[2]); err != ErrInvalidToken {
		t.Fatalf("forged payload accepted: %v", err)
	}

	// signature from a different secret
	other := NewTokenManager([]byte("another-secret-another-secret-123"), "taskapp", time.Hour)
	otherToken, _, _ := other.Issue("user-1", "a@b.com", 0)
	if _, err := m.Verify(otherToken); err != ErrInvalidToken {
		t.Fatalf("token signed with another secret accepted: %v", err)
	}

	// different issuer
	wrongIssuer := NewTokenManager([]byte("0123456789abcdef0123456789abcdef"), "someone-else", time.Hour)
	issuerToken, _, _ := wrongIssuer.Issue("user-1", "a@b.com", 0)
	if _, err := m.Verify(issuerToken); err != ErrInvalidToken {
		t.Fatalf("token with another issuer accepted: %v", err)
	}
}

func TestJWTRejectsAlgNoneAndOtherAlgorithms(t *testing.T) {
	m := newManager()
	enc := base64.RawURLEncoding.EncodeToString
	payload := enc([]byte(`{"sub":"admin","iss":"taskapp","exp":9999999999}`))

	for _, alg := range []string{"none", "None", "RS256", "HS512", ""} {
		header := enc([]byte(`{"alg":"` + alg + `","typ":"JWT"}`))
		if _, err := m.Verify(header + "." + payload + "."); err == nil {
			t.Fatalf("alg %q with empty signature accepted", alg)
		}
		if _, err := m.Verify(header + "." + payload + "." + enc([]byte("sig"))); err == nil {
			t.Fatalf("alg %q accepted", alg)
		}
	}
}

func TestJWTRejectsMalformed(t *testing.T) {
	m := newManager()
	for _, token := range []string{"", "abc", "a.b", "a.b.c.d", "...", "!!!.@@@.###"} {
		if _, err := m.Verify(token); err == nil {
			t.Fatalf("malformed token %q accepted", token)
		}
	}
}
