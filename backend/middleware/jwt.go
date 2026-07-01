package middleware

import (
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"github.com/lunny/tango"
	"net/http"
	"strings"
)

var JwtKey = []byte("super_secret_key_change_me")

type Claims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func RequireAuth() tango.HandlerFunc {
	return func(ctx *tango.Context) {
		authHeader := ctx.Req().Header.Get("Authorization")
		if authHeader == "" {
			ctx.WriteHeader(http.StatusUnauthorized)
			ctx.Write([]byte(`{"error": "Authorization header missing"}`))
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			ctx.WriteHeader(http.StatusUnauthorized)
			ctx.Write([]byte(`{"error": "Invalid Authorization header format"}`))
			return
		}

		tokenString := parts[1]
		claims := &Claims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return JwtKey, nil
		})

		if err != nil || !token.Valid {
			ctx.WriteHeader(http.StatusUnauthorized)
			ctx.Write([]byte(`{"error": "Invalid token"}`))
			return
		}

		ctx.Req().Header.Set("X-User-ID", fmt.Sprintf("%d", claims.UserID))
		ctx.Req().Header.Set("X-User-Role", claims.Role)
		
		ctx.Next()
	}
}

func RequireRole(role string) tango.HandlerFunc {
	return func(ctx *tango.Context) {
		userRole := ctx.Req().Header.Get("X-User-Role")
		if userRole != role {
			ctx.WriteHeader(http.StatusForbidden)
			ctx.Write([]byte(`{"error": "Forbidden: insufficient permissions"}`))
			return
		}
		ctx.Next()
	}
}
