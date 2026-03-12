package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"ticket-system/pkg/utils"
)

type ctxKey string

const claimsKey ctxKey = "auth_claims"

func RequireAuth(requiredRole string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if auth == "" {
				writeJSONError(w, http.StatusUnauthorized, "missing Authorization header")
				return
			}

			parts := strings.SplitN(auth, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				writeJSONError(w, http.StatusUnauthorized, "invalid Authorization header")
				return
			}

			claims, err := utils.ParseToken(parts[1])
			if err != nil {
				writeJSONError(w, http.StatusUnauthorized, "invalid token")
				return
			}

			role, _ := claims["role"].(string)
			if requiredRole != "" && role != requiredRole {
				writeJSONError(w, http.StatusForbidden, "insufficient role")
				return
			}

			ctx := context.WithValue(r.Context(), claimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func Claims(r *http.Request) jwt.MapClaims {
	if v := r.Context().Value(claimsKey); v != nil {
		if c, ok := v.(jwt.MapClaims); ok {
			return c
		}
	}
	return nil
}

func AccountID(r *http.Request) int {
	claims := Claims(r)
	if claims == nil {
		return 0
	}
	switch v := claims["account_id"].(type) {
	case float64:
		return int(v)
	case int:
		return v
	default:
		return 0
	}
}

func Department(r *http.Request) string {
	claims := Claims(r)
	if claims == nil {
		return ""
	}
	if v, ok := claims["department"].(string); ok {
		return v
	}
	return ""
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

