package adapters

import (
	"context"
	"fmt"
	"goakm/internal/adapters/jwtx"
	"net/http"
	"strings"
)

const userIDKey string = "userID"

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		parts := strings.SplitN(authHeader, " ", 2)
		tokenString := parts[1]
		fmt.Println(tokenString)
		claims, err := jwtx.ParseToken(tokenString)
		if err != nil {
			http.Error(w, "invalid or expired token", http.StatusUnauthorized)
			return
		}

		sub, ok := claims["sub"]
		if !ok {
			http.Error(w, "invalid token claims", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, sub)
		next(w, r.WithContext(ctx))
	}
}
