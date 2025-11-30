package jwt

import (
	"errors"
	"time"

	jwtV5 "github.com/golang-jwt/jwt/v5"
)

var (
	AccessTokenExpireDuration  = 1 * time.Hour
	RefreshTokenExpireDuration = 7 * 24 * time.Hour
	CompanyName                = "company-name"
)

type Manager struct {
	secretKey string
}

func NewManager(secretKey string) *Manager {
	return &Manager{
		secretKey: secretKey,
	}
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

func (m *Manager) generateAccessToken(userID string) (string, error) {
	now := time.Now()
	claims := &jwtV5.RegisteredClaims{
		Subject:   userID,
		Issuer:    CompanyName,
		IssuedAt:  jwtV5.NewNumericDate(now),
		ExpiresAt: jwtV5.NewNumericDate(now.Add(AccessTokenExpireDuration)),
		NotBefore: jwtV5.NewNumericDate(now),
	}

	token := jwtV5.NewWithClaims(jwtV5.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.secretKey))
}

func (m *Manager) generateRefreshToken(userID string) (string, error) {
	now := time.Now()
	claims := &jwtV5.RegisteredClaims{
		Subject:   userID,
		Issuer:    CompanyName,
		IssuedAt:  jwtV5.NewNumericDate(now),
		ExpiresAt: jwtV5.NewNumericDate(now.Add(RefreshTokenExpireDuration)),
		NotBefore: jwtV5.NewNumericDate(now),
	}
	token := jwtV5.NewWithClaims(jwtV5.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.secretKey))
}

func (m *Manager) GenerateTokenPair(userID string) (*TokenPair, error) {
	accessToken, err := m.generateAccessToken(userID)
	if err != nil {
		return nil, err
	}

	refreshToken, err := m.generateRefreshToken(userID)
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (m *Manager) ValidateAccessToken(tokenString string) (*jwtV5.RegisteredClaims, error) {
	token, err := jwtV5.ParseWithClaims(tokenString, &jwtV5.RegisteredClaims{}, func(token *jwtV5.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwtV5.SigningMethodHMAC); !ok {
			return nil, jwtV5.ErrTokenMalformed
		}
		return []byte(m.secretKey), nil
	})

	if err != nil {
		if errors.Is(err, jwtV5.ErrTokenExpired) {
			return nil, jwtV5.ErrTokenExpired
		}
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(*jwtV5.RegisteredClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}

	return claims, nil
}

func (m *Manager) ValidateRefreshToken(tokenString string) (*jwtV5.RegisteredClaims, error) {
	token, err := jwtV5.ParseWithClaims(tokenString, &jwtV5.RegisteredClaims{}, func(token *jwtV5.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwtV5.SigningMethodHMAC); !ok {
			return nil, jwtV5.ErrTokenMalformed
		}
		return []byte(m.secretKey), nil
	})

	if err != nil {
		if errors.Is(err, jwtV5.ErrTokenExpired) {
			return nil, jwtV5.ErrTokenExpired
		}
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(*jwtV5.RegisteredClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}

	return claims, nil
}
