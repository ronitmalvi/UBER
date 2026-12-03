package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
)

const (
	testSecret   = "test-secret-test-secret-test-secret-1234"
	testIssuer   = "uber-auth"
	testAudience = "uber-api"
)

func sign(t *testing.T, method jwt.SigningMethod, key any, claims Claims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return token
}

func validClaims() Claims {
	now := time.Now()
	return Claims{
		Role: RoleRider,
		Name: "Asha",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "42",
			Issuer:    testIssuer,
			Audience:  jwt.ClaimStrings{testAudience},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
		},
	}
}

func newVerifier(t *testing.T) *Verifier {
	v, err := NewVerifier(testSecret, testIssuer, testAudience)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestVerifyValidToken(t *testing.T) {
	id, err := newVerifier(t).Verify(sign(t, jwt.SigningMethodHS256, []byte(testSecret), validClaims()))
	if err != nil {
		t.Fatalf("expected valid token, got %v", err)
	}
	if id.UserID != 42 || id.Role != RoleRider || id.Name != "Asha" {
		t.Fatalf("unexpected identity %+v", id)
	}
}

func TestVerifyRejectsBadTokens(t *testing.T) {
	v := newVerifier(t)

	expired := validClaims()
	expired.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour))

	wrongIssuer := validClaims()
	wrongIssuer.Issuer = "someone-else"

	wrongAudience := validClaims()
	wrongAudience.Audience = jwt.ClaimStrings{"other-api"}

	noExpiry := validClaims()
	noExpiry.ExpiresAt = nil

	badRole := validClaims()
	badRole.Role = "ADMIN"

	badSubject := validClaims()
	badSubject.Subject = "abc"

	cases := map[string]string{
		"wrong secret":   sign(t, jwt.SigningMethodHS256, []byte("another-secret"), validClaims()),
		"HS512":          sign(t, jwt.SigningMethodHS512, []byte(testSecret), validClaims()),
		"alg none":       sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, validClaims()),
		"expired":        sign(t, jwt.SigningMethodHS256, []byte(testSecret), expired),
		"wrong issuer":   sign(t, jwt.SigningMethodHS256, []byte(testSecret), wrongIssuer),
		"wrong audience": sign(t, jwt.SigningMethodHS256, []byte(testSecret), wrongAudience),
		"no expiry":      sign(t, jwt.SigningMethodHS256, []byte(testSecret), noExpiry),
		"unknown role":   sign(t, jwt.SigningMethodHS256, []byte(testSecret), badRole),
		"bad subject":    sign(t, jwt.SigningMethodHS256, []byte(testSecret), badSubject),
		"garbage":        "not.a.token",
	}

	for name, token := range cases {
		if _, err := v.Verify(token); !errors.Is(err, apperrors.ErrUnauthorized) {
			t.Errorf("%s: expected unauthorized, got %v", name, err)
		}
	}
}

func TestNewVerifierRequiresSecret(t *testing.T) {
	if _, err := NewVerifier("", testIssuer, testAudience); err == nil {
		t.Fatal("expected error for empty secret")
	}
}
