package middleware

import (
	"net/http"
	"strings"

	"go-auth-server/utils"
)

func AuthMiddleware(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		authHeader := r.Header.Get("Authorization")

		if authHeader == "" {

			http.Error(w, "Unauthorized", 401)
			return
		}

		tokenString := strings.Split(authHeader, " ")[1]

		_, err := utils.VerifyJWT(tokenString)

		if err != nil {

			http.Error(w, "Invalid token", 401)
			return
		}

		next.ServeHTTP(w, r)
	})
}
