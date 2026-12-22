package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func HashPassword(password string) (string, error) {
	enc, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", err
	}
	return enc, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, err
	}
	return match, nil
}

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)),
		Subject:   userID.String(),
	})

	valid, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		return "", err
	}

	return valid, nil
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	type MyCustomClaims struct {
		Token []byte `json:"token"`
		jwt.RegisteredClaims
	}

	var CustomClaims MyCustomClaims

	valid, err := jwt.ParseWithClaims(tokenString, &CustomClaims, func(token *jwt.Token) (any, error) {
		return []byte(tokenSecret), nil
	})
	if err != nil {
		return uuid.UUID{}, err
	}

	id, err := valid.Claims.GetSubject()
	if err != nil {
		return uuid.UUID{}, err
	}

	userId, err := uuid.Parse(id)

	return userId, nil
}

func GetBearerToken(headers http.Header) (string, error) {
	auth := headers.Get("Authorization")
	val := strings.TrimPrefix(auth, "Bearer")
	if strings.HasPrefix(auth, "Bearer") == false {
		return "", errors.New("Unauthorized")
	}
	if val == "" {
		return "", errors.New("Unauthorized")
	}
	return strings.TrimSpace(val), nil
}

func GetApiToken(headers http.Header) (string, error) {
	auth := headers.Get("Authorization")
	val := strings.TrimPrefix(auth, "ApiKey")
	if strings.HasPrefix(auth, "ApiKey") == false {
		return "", errors.New("Unauthorized")
	}
	if val == "" {
		return "", errors.New("Unauthorized")
	}
	return strings.TrimSpace(val), nil
}
