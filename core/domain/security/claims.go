package security

import (
	"crypto/sha3"
	"errors"
	"fmt"
	"strconv"

	"github.com/golang-jwt/jwt/v5"
)

type AuthClaims struct {
	jwt.RegisteredClaims
	UserId    int    `json:"-"`
	Roles     []Role `json:"auth"`
	Nonce     string `json:"nonce"`
	UserIdStr string `json:"userId"`
}

var (
	ErrTokenInvalid        = errors.New("invalid token")
	ErrTokenExpired        = errors.New("token expired")
	ErrClaimsNotFound      = errors.New("claims not found")
	ErrInvalidClaimsFormat = errors.New("claims format invalid")
)

func ParseToken(tokenString string, secretKey string) (*AuthClaims, error) {
	secretKeyDigest := sha3.New256()
	secretKeyDigest.Write([]byte(secretKey))
	secretKeyBytes := secretKeyDigest.Sum(nil)

	claims := &AuthClaims{}
	parsedToken, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		return secretKeyBytes, nil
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
	userId, err := strconv.Atoi(claims.UserIdStr)
	if err != nil {
		return nil, fmt.Errorf("%w: user id should be a valid integer", ErrTokenInvalid)
	}
	claims.UserId = userId

	return claims, nil
}

func CreateToken(claims *AuthClaims, secretKey string) (string, error) {
	claims.UserIdStr = fmt.Sprint(claims.UserId)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", fmt.Errorf("could not sign token: %w", err)
	}
	return signed, nil
}
