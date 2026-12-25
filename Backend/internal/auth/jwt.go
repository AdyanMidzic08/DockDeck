package auth

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const minimumSecretKeyLength = 32

func loadSecretKey() ([]byte, error) {
	secretKey := []byte(os.Getenv("JWT_SECRET"))
	if len(secretKey) < minimumSecretKeyLength {
		return nil, errors.New("JWT_SECRET must be at least 32 bytes long")
	}

	return secretKey, nil
}

func CreateToken(username string) (string, error) {
	secretKey, err := loadSecretKey()
	if err != nil {
		return "", fmt.Errorf("load secret key: %w", err)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"username": username,
			"exp":      time.Now().Add(time.Hour * 24).Unix(),
		})

	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}

	return tokenString, nil
}

func VerifyToken(tokenString string) error {
	secretKey, err := loadSecretKey()
	if err != nil {
		return fmt.Errorf("load secret key: %w", err)
	}

	returnSecretKey := func(token *jwt.Token) (any, error) {
		return secretKey, nil
	}

	_, err = jwt.Parse(
		tokenString,
		returnSecretKey,
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return fmt.Errorf("verify token: %w", err)
	}

	return nil
}
