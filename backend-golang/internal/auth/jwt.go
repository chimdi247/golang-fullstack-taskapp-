package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Errors returned by Verify. Callers should treat all of them as "401 Unauthorized".
var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token expired")
)

// Claims are the registered and private claims carried by an access token.
type Claims struct {
	Subject      string `json:"sub"`
	Email        string `json:"email"`
	TokenVersion int    `json:"tv"`
	Issuer       string `json:"iss"`
	IssuedAt     int64  `json:"iat"`
	ExpiresAt    int64  `json:"exp"`
}

type header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

// TokenManager issues and verifies HS256 JSON Web Tokens (RFC 7519) using only the standard library.
//
// The verifier accepts exactly one algorithm (HS256), so the classic "alg: none" and RS256->HS256
// confusion attacks are impossible. Swapping this for github.com/golang-jwt/jwt/v5 only requires
// re-implementing Issue and Verify.
type TokenManager struct {
	secret []byte
	issuer string
	ttl    time.Duration
	now    func() time.Time
}

// NewTokenManager creates a manager. secret should be at least 32 random bytes.
func NewTokenManager(secret []byte, issuer string, ttl time.Duration) *TokenManager {
	return &TokenManager{secret: secret, issuer: issuer, ttl: ttl, now: time.Now}
}

// SetClock replaces the time source (tests).
func (m *TokenManager) SetClock(now func() time.Time) { m.now = now }

var b64 = base64.RawURLEncoding

// Issue signs a token for the user and returns it with its expiry time.
func (m *TokenManager) Issue(userID, email string, tokenVersion int) (string, time.Time, error) {
	now := m.now()
	expires := now.Add(m.ttl)

	headerJSON, err := json.Marshal(header{Alg: "HS256", Typ: "JWT"})
	if err != nil {
		return "", time.Time{}, err
	}
	claimsJSON, err := json.Marshal(Claims{
		Subject:      userID,
		Email:        email,
		TokenVersion: tokenVersion,
		Issuer:       m.issuer,
		IssuedAt:     now.Unix(),
		ExpiresAt:    expires.Unix(),
	})
	if err != nil {
		return "", time.Time{}, err
	}

	signingInput := b64.EncodeToString(headerJSON) + "." + b64.EncodeToString(claimsJSON)
	return signingInput + "." + b64.EncodeToString(m.sign(signingInput)), expires, nil
}

// Verify checks the signature, algorithm, issuer and expiry and returns the claims.
func (m *TokenManager) Verify(token string) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	headerJSON, err := b64.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var h header
	if err := json.Unmarshal(headerJSON, &h); err != nil || h.Alg != "HS256" {
		return nil, ErrInvalidToken // rejects "none", RS256, ...
	}

	signature, err := b64.DecodeString(parts[2])
	if err != nil {
		return nil, ErrInvalidToken
	}
	// constant-time comparison
	if !hmac.Equal(signature, m.sign(parts[0]+"."+parts[1])) {
		return nil, ErrInvalidToken
	}

	claimsJSON, err := b64.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var claims Claims
	if err := json.Unmarshal(claimsJSON, &claims); err != nil {
		return nil, ErrInvalidToken
	}
	if claims.Issuer != m.issuer || claims.Subject == "" {
		return nil, ErrInvalidToken
	}
	if claims.ExpiresAt == 0 || m.now().Unix() >= claims.ExpiresAt {
		return nil, ErrExpiredToken
	}
	return &claims, nil
}

func (m *TokenManager) sign(signingInput string) []byte {
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(signingInput))
	return mac.Sum(nil)
}
