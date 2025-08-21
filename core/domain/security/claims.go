package security

import (
	"errors"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

type AuthClaims struct {
	jwt.RegisteredClaims
	UserId int    `json:"userId"`
	Roles  []Role `json:"auth"`
	Nonce  string `json:"nonce"`
}

var (
	ErrTokenInvalid        = errors.New("invalid token")
	ErrTokenExpired        = errors.New("token expired")
	ErrClaimsNotFound      = errors.New("claims not found")
	ErrInvalidClaimsFormat = errors.New("claims format invalid")
)

func ParseToken(tokenString string, secretKey string) (*AuthClaims, error) {
	claims := &AuthClaims{}
	parsedToken, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		return []byte(secretKey), nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, fmt.Errorf("%w: %v", ErrTokenInvalid, err)
	}
	if !parsedToken.Valid {
		return nil, ErrTokenInvalid
	}

	return claims, nil
}

func CreateToken(claims *AuthClaims, secretKey string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", fmt.Errorf("could not sign token: %w", err)
	}
	return signed, nil
}
