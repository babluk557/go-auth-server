package routes

import (
	"net/http"

	"go-auth-server/controllers"
	"go-auth-server/middleware"

	"github.com/gorilla/mux"
)

func SetupRoutes() *mux.Router {

	router := mux.NewRouter()

	// Root route (IMPORTANT for browser test)
	router.HandleFunc("/", RootHandler).Methods("GET")

	// Health check
	router.HandleFunc("/health", HealthCheck).Methods("GET")

	// Auth routes
	authRouter := router.PathPrefix("/auth").Subrouter()
	authRouter.HandleFunc("/register", controllers.RegisterHandler).Methods("POST")
	authRouter.HandleFunc("/login", controllers.LoginHandler).Methods("POST")

	// Protected route
	router.Handle(
		"/protected",
		middleware.AuthMiddleware(http.HandlerFunc(Protected)),
	).Methods("GET")

	return router
}

// Root handler
func RootHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	w.Write([]byte(`{
		"message": "Auth Server Running 🚀",
		"status": "success"
	}`))
}

// Health check handler
func HealthCheck(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	w.Write([]byte(`{
		"status": "OK"
	}`))
}

// Protected route handler
func Protected(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	w.Write([]byte(`{
		"message": "Protected route accessed",
		"status": "success"
	}`))
}
