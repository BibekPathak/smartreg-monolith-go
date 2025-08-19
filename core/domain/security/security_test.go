package security_test

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/security"
)

const testSecret = "my-secret"
const wrongSecret = "wrong-secret"

func TestCreateAndParseToken_Success(t *testing.T) {
	claims := &security.AuthClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
		},
		UserId: 101,
		Roles:  []security.Role{"admin", "user"},
	}

	tokenString, err := security.CreateToken(claims, testSecret)
	if err != nil {
		t.Fatalf("unexpected error creating token: %v", err)
	}

	parsed, err := security.ParseToken(tokenString, testSecret)
	if err != nil {
		t.Fatalf("unexpected error parsing token: %v", err)
	}

	if parsed.UserId != 101 {
		t.Errorf("expected userId=101, got %d", parsed.UserId)
	}
	if len(parsed.Roles) != 2 || parsed.Roles[0] != "admin" {
		t.Errorf("expected roles [admin user], got %+v", parsed.Roles)
	}
}

func TestParseToken_Expired(t *testing.T) {
	claims := &security.AuthClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Minute)), // already expired
		},
		UserId: 42,
	}

	tokenString, err := security.CreateToken(claims, testSecret)
	if err != nil {
		t.Fatalf("failed to create token: %v", err)
	}

	_, err = security.ParseToken(tokenString, testSecret)
	if err != security.ErrTokenExpired {
		t.Errorf("expected ErrTokenExpired, got %v", err)
	}
}

func TestParseToken_InvalidSignature(t *testing.T) {
	claims := &security.AuthClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
		},
		UserId: 55,
	}

	tokenString, err := security.CreateToken(claims, wrongSecret) // sign with wrong key
	if err != nil {
		t.Fatalf("failed to create token: %v", err)
	}

	_, err = security.ParseToken(tokenString, testSecret) // parse with correct key
	if err == nil || err == security.ErrTokenExpired {
		t.Errorf("expected ErrTokenInvalid, got %v", err)
	}
}

func TestParseToken_Malformed(t *testing.T) {
	badToken := "not-a-valid-jwt"

	_, err := security.ParseToken(badToken, testSecret)
	if err == nil {
		t.Fatal("expected error for malformed token, got nil")
	}
}

func TestAllRoles_Length(t *testing.T) {
	roles := security.AllRoles()
	if len(roles) != 10 {
		t.Fatalf("expected 10 roles, got %d", len(roles))
	}
}
