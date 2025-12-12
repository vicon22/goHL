package main

import (
	"flag"
	"go-microservice/handlers"
	"go-microservice/metrics"
	"go-microservice/services"
	"go-microservice/utils"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

func main() {
	port := flag.String("port", "8080", "Server port")
	minioEndpoint := flag.String("minio-endpoint", "localhost:9000", "MinIO endpoint")
	minioAccessKey := flag.String("minio-access-key", "minioadmin", "MinIO access key")
	minioSecretKey := flag.String("minio-secret-key", "minioadmin", "MinIO secret key")
	minioBucket := flag.String("minio-bucket", "users", "MinIO bucket name")
	minioUseSSL := flag.Bool("minio-use-ssl", false, "Use SSL for MinIO")
	flag.Parse()

	userService := services.NewUserService()

	var integrationService *services.IntegrationService
	if os.Getenv("ENABLE_MINIO") != "false" {
		var err error
		integrationService, err = services.NewIntegrationService(
			*minioEndpoint,
			*minioAccessKey,
			*minioSecretKey,
			*minioBucket,
			*minioUseSSL,
		)
		if err != nil {
			log.Printf("Warning: Failed to initialize MinIO integration: %v", err)
			log.Println("Continuing without MinIO integration...")
			integrationService = nil
		} else {
			log.Println("MinIO integration initialized successfully")
		}
	}

	userHandler := handlers.NewUserHandler(userService, integrationService)
	integrationHandler := handlers.NewIntegrationHandler(integrationService)

	router := mux.NewRouter()

	router.Use(utils.RateLimitMiddleware)
	router.Use(metrics.MetricsMiddleware)

	api := router.PathPrefix("/api").Subrouter()

	api.HandleFunc("/users", userHandler.GetAllUsers).Methods("GET")
	api.HandleFunc("/users/{id:[0-9]+}", userHandler.GetUserByID).Methods("GET")
	api.HandleFunc("/users", userHandler.CreateUser).Methods("POST")
	api.HandleFunc("/users/{id:[0-9]+}", userHandler.UpdateUser).Methods("PUT")
	api.HandleFunc("/users/{id:[0-9]+}", userHandler.DeleteUser).Methods("DELETE")

	if integrationService != nil {
		api.HandleFunc("/integration/users/{id:[0-9]+}/storage", integrationHandler.GetUserFromStorage).Methods("GET")
	}

	router.Handle("/metrics", metrics.GetMetricsHandler()).Methods("GET")

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	log.Printf("Server starting on port %s", *port)
	log.Printf("Metrics available at http://localhost:%s/metrics", *port)
	log.Printf("API available at http://localhost:%s/api", *port)
	
	if err := http.ListenAndServe(":"+*port, router); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

