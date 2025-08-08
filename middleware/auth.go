package middleware

import (
	"net/http"
	"strings"

	"CRUD_API/utils"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			// No token → just continue without userID
			next.ServeHTTP(w, r)
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		userID, err := utils.ValidateJWT(tokenStr)
		if err != nil {
			// Invalid token → just continue without userID
			next.ServeHTTP(w, r)
			return
		}

		// Put userID in context
		ctx := utils.SetUserID(r.Context(), userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
