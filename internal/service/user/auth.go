package user

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/argon2"

	"github.com/HeyReyHR/app/internal/config"
	"github.com/HeyReyHR/app/internal/model"
)

const (
	argon2Time    = 1
	argon2Memory  = 64 * 1024
	argon2Threads = 4
	argon2KeyLen  = 32
	argon2SaltLen = 16
)

func HashPassword(password string) (string, error) {
	salt := make([]byte, argon2SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey(
		[]byte(passWithSalt(password)),
		salt,
		argon2Time,
		argon2Memory,
		argon2Threads,
		argon2KeyLen,
	)

	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)
	return encodedSalt + ":" + encodedHash, nil
}

func CheckPasswordHash(password, encodedHash string) bool {
	parts := strings.Split(encodedHash, ":")
	if len(parts) != 2 {
		return false
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}

	hash := argon2.IDKey(
		[]byte(passWithSalt(password)),
		salt,
		argon2Time,
		argon2Memory,
		argon2Threads,
		argon2KeyLen,
	)

	if len(hash) != len(expectedHash) {
		return false
	}

	for i := range hash {
		if hash[i] != expectedHash[i] {
			return false
		}
	}

	return true
}

func passWithSalt(password string) string {
	return password + config.AppConfig().Password.PasswordSalt()
}

func GenerateAccessToken(userId string, role model.Role, accessTokenTtl time.Duration) (string, error) {
	expiresAt := time.Now().Add(accessTokenTtl)

	claims := jwt.MapClaims{
		"sub":  userId,
		"role": role,
		"exp":  expiresAt.Unix(),
		"iat":  time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(config.AppConfig().Password.JWTSecret()))
	if err != nil {
		return "", model.ErrGenerateTokenFailed
	}

	return tokenString, nil
}

func (s *service) ValidateAccessToken(tokenString string) (*model.Claims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, model.ErrMalformedToken
		}
		return []byte(config.AppConfig().Password.JWTSecret()), nil
	})
	if err != nil || !token.Valid {
		return nil, model.ErrMalformedToken
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, model.ErrMalformedToken
	}

	exp, ok := claims["exp"].(float64)
	if !ok {
		return nil, model.ErrMalformedToken
	}

	expiresAt := time.Unix(int64(exp), 0)
	if time.Now().After(expiresAt) {
		return nil, model.ErrMalformedToken
	}

	userId, ok := claims["sub"].(string)
	if !ok {
		return nil, model.ErrMalformedToken
	}

	roleToken, ok := claims["role"].(string)
	if !ok {
		return nil, model.ErrMalformedToken
	}

	role := model.Role(roleToken)
	if role != model.VIEWER && role != model.ADMIN && role != model.APPROVER && role != model.EXPERIMENTER {
		return nil, model.ErrMalformedToken
	}

	return &model.Claims{
		Id:   userId,
		Role: role,
	}, nil
}
