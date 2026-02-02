package service

import (
	model "GC3/Model"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

var ErrUnauthorized = errors.New("invalid token")
var ErrBadRequest = errors.New("invalid request")

type AuthService struct {
	secret []byte
	ttl    time.Duration
}

type authClaims struct {
	UserID int    `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func NewAuthService(secret string, expiryMinutes int) *AuthService {
	if expiryMinutes <= 0 {
		expiryMinutes = 60
	}
	return &AuthService{
		secret: []byte(secret),
		ttl:    time.Duration(expiryMinutes) * time.Minute,
	}
}

// Token generator
func (s *AuthService) GenerateToken(userID int, email string) (string, error) {
	userIDstr := strconv.Itoa(userID)
	email = strings.TrimSpace(email)
	if userIDstr == "" || email == "" {
		return "", ErrBadRequest
	}

	claims := authClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   userIDstr,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

// Parsing token for testing
func (s *AuthService) ParseToken(c echo.Context) (model.UserInfoResponse, error) {
	authHeader := c.Request().Header.Get("Authorization")

	if !strings.HasPrefix(authHeader, "Bearer ") {
		return model.UserInfoResponse{}, ErrUnauthorized
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	claims := &authClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, ErrUnauthorized
		}
		return s.secret, nil
	})
	if err != nil || !token.Valid {
		return model.UserInfoResponse{}, ErrUnauthorized
	}

	return model.UserInfoResponse{
		UserID: claims.UserID,
		Email:  claims.Email,
	}, nil
}

// Middleware JWT
func (s *AuthService) JWTMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			header := c.Request().Header.Get("Authorization")
			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" || strings.TrimSpace(parts[1]) == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing or invalid token")
			}

			tokenStr := strings.TrimSpace(parts[1])
			token, err := jwt.ParseWithClaims(tokenStr, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
				if token.Method != jwt.SigningMethodHS256 {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return []byte(s.secret), nil
			})
			if err != nil || !token.Valid {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
			}

			if claims, ok := token.Claims.(*jwt.RegisteredClaims); ok {
				c.Set("user", claims.Subject)
			}
			return next(c)
		}
	}
}
