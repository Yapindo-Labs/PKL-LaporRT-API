package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/service"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/pkg/response"
	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const (
	userIDContextKey   contextKey = "auth_user_id"
	usernameContextKey contextKey = "auth_username"
	userRoleContextKey contextKey = "auth_user_role"
)

func Authenticate(jwtSecret string) func(http.Handler) http.Handler {
	secretBytes := []byte(jwtSecret)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			if authHeader == "" || !strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
				response.Error(w, http.StatusUnauthorized, "Token tidak valid atau telah kedaluwarsa")
				return
			}

			tokenStr := strings.TrimSpace(authHeader[7:])
			if tokenStr == "" {
				response.Error(w, http.StatusUnauthorized, "Token tidak valid atau telah kedaluwarsa")
				return
			}

			claims := &service.JWTClaims{}
			token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, errors.New("unexpected signing method")
				}
				return secretBytes, nil
			})
			if err != nil || !token.Valid || claims.UserID == 0 {
				response.Error(w, http.StatusUnauthorized, "Token tidak valid atau telah kedaluwarsa")
				return
			}

			ctx := context.WithValue(r.Context(), userIDContextKey, claims.UserID)
			ctx = context.WithValue(ctx, usernameContextKey, claims.Username)
			ctx = context.WithValue(ctx, userRoleContextKey, claims.Role)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRoles memastikan user yang login memiliki salah satu role yang diizinkan.
func RequireRoles(forbiddenMsg string, allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role := GetUserRole(r.Context())
			for _, allowed := range allowedRoles {
				if role == allowed {
					next.ServeHTTP(w, r)
					return
				}
			}

			if forbiddenMsg == "" {
				forbiddenMsg = "Anda tidak memiliki akses ke endpoint ini"
			}
			response.Error(w, http.StatusForbidden, forbiddenMsg)
		})
	}
}

func GetUserID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDContextKey).(int64)
	return id, ok
}

func GetUserRole(ctx context.Context) string {
	role, _ := ctx.Value(userRoleContextKey).(string)
	return role
}